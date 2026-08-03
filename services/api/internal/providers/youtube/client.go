package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/kika-app/kika/services/api/internal/providers"
)

const (
	defaultBaseURL = "https://www.googleapis.com/youtube/v3"
	httpTimeout    = 20 * time.Second
)

var (
	videoIDPattern   = regexp.MustCompile(`(?i)(?:youtube\.com/(?:watch\?v=|embed/|shorts/)|youtu\.be/)([A-Za-z0-9_-]{6,})`)
	channelIDPattern = regexp.MustCompile(`(?i)youtube\.com/(?:channel/|c/|@)?([A-Za-z0-9_-]+)`)
)

type Connector struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type Video struct {
	ID          string
	Title       string
	Description string
	ChannelID   string
	ChannelTitle string
	PublishedAt time.Time
	DurationSeconds int
	EmbedURL    string
	WatchURL    string
}

func NewConnector(apiKey string) *Connector {
	return &Connector{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: httpTimeout,
		},
	}
}

func (c *Connector) Name() string { return "youtube" }

func (c *Connector) APIKey() string { return c.apiKey }

func (c *Connector) Configured() bool { return c.apiKey != "" }

func ParseVideoID(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("empty youtube video id")
	}
	if matched := videoIDPattern.FindStringSubmatch(raw); len(matched) == 2 {
		return matched[1], nil
	}
	if regexp.MustCompile(`^[A-Za-z0-9_-]{6,}$`).MatchString(raw) {
		return raw, nil
	}
	return "", fmt.Errorf("invalid youtube video id or url")
}

func ParseChannelID(raw string) string {
	raw = strings.TrimSpace(raw)
	if matched := channelIDPattern.FindStringSubmatch(raw); len(matched) == 2 {
		return matched[1]
	}
	return raw
}

func EmbedURLFor(videoID string) string {
	return "https://www.youtube.com/embed/" + videoID
}

func WatchURLFor(videoID string) string {
	return "https://www.youtube.com/watch?v=" + videoID
}

func (c *Connector) FetchMovie(ctx context.Context, providerContentID string) (*providers.ImportedMovie, error) {
	video, err := c.GetVideo(ctx, providerContentID)
	if err != nil {
		return nil, err
	}
	embed := video.EmbedURL
	watch := video.WatchURL
	return &providers.ImportedMovie{
		Provider:          "youtube",
		ProviderContentID: video.ID,
		Title:             video.Title,
		Description:       video.Description,
		DurationSeconds:   video.DurationSeconds,
		PlaybackMode:      "IN_APP",
		EmbedURL:          &embed,
		ExternalURL:       &watch,
		EmbeddingAllowed:  true,
		SyncSupported:     true,
	}, nil
}

func (c *Connector) FetchChanges(ctx context.Context, cursor string) ([]providers.ImportedMovie, string, error) {
	return nil, cursor, fmt.Errorf("use channel ingest for youtube")
}

func (c *Connector) VerifySource(ctx context.Context, providerContentID string) (*providers.SourceVerification, error) {
	video, err := c.GetVideo(ctx, providerContentID)
	if err != nil {
		return &providers.SourceVerification{
			ProviderContentID: providerContentID,
			Status:            "REJECTED",
			CheckedAt:         time.Now().UTC(),
			FailureReason:     err.Error(),
		}, nil
	}
	return &providers.SourceVerification{
		ProviderContentID: video.ID,
		Embeddable:        true,
		Public:            true,
		Status:            "SOURCE_VERIFIED",
		CheckedAt:         time.Now().UTC(),
	}, nil
}

func (c *Connector) CheckAvailability(ctx context.Context, providerContentID string, countryCode string) (bool, error) {
	_, err := c.GetVideo(ctx, providerContentID)
	return err == nil, err
}

func (c *Connector) GetVideo(ctx context.Context, videoID string) (*Video, error) {
	id, err := ParseVideoID(videoID)
	if err != nil {
		return nil, err
	}
	if !c.Configured() {
		// Manual attach works without API key — synthesize URLs only.
		return &Video{
			ID:       id,
			Title:    id,
			EmbedURL: EmbedURLFor(id),
			WatchURL: WatchURLFor(id),
		}, nil
	}

	var payload struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title        string `json:"title"`
				Description  string `json:"description"`
				ChannelID    string `json:"channelId"`
				ChannelTitle string `json:"channelTitle"`
				PublishedAt  string `json:"publishedAt"`
			} `json:"snippet"`
			ContentDetails struct {
				Duration string `json:"duration"`
			} `json:"contentDetails"`
			Status struct {
				Embeddable bool   `json:"embeddable"`
				Privacy    string `json:"privacyStatus"`
			} `json:"status"`
		} `json:"items"`
	}

	values := url.Values{}
	values.Set("part", "snippet,contentDetails,status")
	values.Set("id", id)
	if err := c.getJSON(ctx, "/videos", values, &payload); err != nil {
		return nil, err
	}
	if len(payload.Items) == 0 {
		return nil, fmt.Errorf("youtube video not found")
	}
	item := payload.Items[0]
	if item.Status.Privacy != "public" || !item.Status.Embeddable {
		return nil, fmt.Errorf("youtube video is not publicly embeddable")
	}

	publishedAt, _ := time.Parse(time.RFC3339, item.Snippet.PublishedAt)
	return &Video{
		ID:              item.ID,
		Title:           item.Snippet.Title,
		Description:     item.Snippet.Description,
		ChannelID:       item.Snippet.ChannelID,
		ChannelTitle:    item.Snippet.ChannelTitle,
		PublishedAt:     publishedAt,
		DurationSeconds: parseISODuration(item.ContentDetails.Duration),
		EmbedURL:        EmbedURLFor(item.ID),
		WatchURL:        WatchURLFor(item.ID),
	}, nil
}

func (c *Connector) ResolveChannel(ctx context.Context, channelRef string) (channelID, title, uploadsPlaylistID string, err error) {
	ref := ParseChannelID(channelRef)
	if !c.Configured() {
		return "", "", "", fmt.Errorf("YOUTUBE_API_KEY is not configured")
	}

	// Direct channel IDs start with UC.
	if strings.HasPrefix(ref, "UC") && len(ref) >= 20 {
		var payload struct {
			Items []struct {
				ID      string `json:"id"`
				Snippet struct {
					Title string `json:"title"`
				} `json:"snippet"`
				ContentDetails struct {
					RelatedPlaylists struct {
						Uploads string `json:"uploads"`
					} `json:"relatedPlaylists"`
				} `json:"contentDetails"`
			} `json:"items"`
		}
		values := url.Values{}
		values.Set("part", "snippet,contentDetails")
		values.Set("id", ref)
		if err := c.getJSON(ctx, "/channels", values, &payload); err != nil {
			return "", "", "", err
		}
		if len(payload.Items) == 0 {
			return "", "", "", fmt.Errorf("youtube channel not found")
		}
		item := payload.Items[0]
		return item.ID, item.Snippet.Title, item.ContentDetails.RelatedPlaylists.Uploads, nil
	}

	// Handle @handles via search.
	handle := strings.TrimPrefix(ref, "@")
	var searchPayload struct {
		Items []struct {
			Snippet struct {
				ChannelID    string `json:"channelId"`
				ChannelTitle string `json:"channelTitle"`
			} `json:"snippet"`
		} `json:"items"`
	}
	values := url.Values{}
	values.Set("part", "snippet")
	values.Set("type", "channel")
	values.Set("q", handle)
	values.Set("maxResults", "1")
	if err := c.getJSON(ctx, "/search", values, &searchPayload); err != nil {
		return "", "", "", err
	}
	if len(searchPayload.Items) == 0 {
		return "", "", "", fmt.Errorf("youtube channel not found for %q", channelRef)
	}
	return c.ResolveChannel(ctx, searchPayload.Items[0].Snippet.ChannelID)
}

func (c *Connector) ListUploads(ctx context.Context, uploadsPlaylistID string, maxResults int) ([]Video, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("YOUTUBE_API_KEY is not configured")
	}
	if maxResults <= 0 || maxResults > 50 {
		maxResults = 25
	}

	var playlistPayload struct {
		Items []struct {
			Snippet struct {
				Title       string `json:"title"`
				Description string `json:"description"`
				ChannelID   string `json:"channelId"`
				ChannelTitle string `json:"channelTitle"`
				PublishedAt string `json:"publishedAt"`
				ResourceID  struct {
					VideoID string `json:"videoId"`
				} `json:"resourceId"`
			} `json:"snippet"`
		} `json:"items"`
	}
	values := url.Values{}
	values.Set("part", "snippet")
	values.Set("playlistId", uploadsPlaylistID)
	values.Set("maxResults", fmt.Sprintf("%d", maxResults))
	if err := c.getJSON(ctx, "/playlistItems", values, &playlistPayload); err != nil {
		return nil, err
	}

	out := make([]Video, 0, len(playlistPayload.Items))
	for _, item := range playlistPayload.Items {
		id := item.Snippet.ResourceID.VideoID
		if id == "" {
			continue
		}
		publishedAt, _ := time.Parse(time.RFC3339, item.Snippet.PublishedAt)
		out = append(out, Video{
			ID:           id,
			Title:        item.Snippet.Title,
			Description:  item.Snippet.Description,
			ChannelID:    item.Snippet.ChannelID,
			ChannelTitle: item.Snippet.ChannelTitle,
			PublishedAt:  publishedAt,
			EmbedURL:     EmbedURLFor(id),
			WatchURL:     WatchURLFor(id),
		})
	}
	return out, nil
}

func (c *Connector) getJSON(ctx context.Context, path string, values url.Values, dest any) error {
	if !c.Configured() {
		return fmt.Errorf("YOUTUBE_API_KEY is not configured")
	}
	values.Set("key", c.apiKey)
	endpoint := c.baseURL + path + "?" + values.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("youtube api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.Unmarshal(body, dest)
}

func parseISODuration(raw string) int {
	// Lightweight PT#H#M#S parser.
	raw = strings.TrimPrefix(strings.ToUpper(raw), "PT")
	var hours, minutes, seconds int
	num := ""
	for _, ch := range raw {
		if ch >= '0' && ch <= '9' {
			num += string(ch)
			continue
		}
		value := 0
		fmt.Sscanf(num, "%d", &value)
		num = ""
		switch ch {
		case 'H':
			hours = value
		case 'M':
			minutes = value
		case 'S':
			seconds = value
		}
	}
	return hours*3600 + minutes*60 + seconds
}

// NormalizeTitleForMatch strips trailer/noise suffixes for catalogue matching.
func NormalizeTitleForMatch(title string) string {
	cleaned := title
	replacements := []string{
		"(official trailer)", "official trailer", "trailer", "|",
		"(official video)", "full movie", "4k", "hd",
	}
	lower := strings.ToLower(cleaned)
	for _, token := range replacements {
		lower = strings.ReplaceAll(lower, token, " ")
	}
	lower = regexp.MustCompile(`\([^)]*\)`).ReplaceAllString(lower, " ")
	lower = regexp.MustCompile(`\[[^\]]*\]`).ReplaceAllString(lower, " ")
	lower = regexp.MustCompile(`\s+`).ReplaceAllString(lower, " ")
	return strings.TrimSpace(lower)
}
