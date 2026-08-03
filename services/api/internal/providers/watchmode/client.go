package watchmode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.watchmode.com/v1"
	httpTimeout    = 20 * time.Second
)

type Connector struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type AvailabilitySource struct {
	SourceID   int
	Name       string
	Type       string
	Region     string
	WebURL     string
	Format     string
	Price      *float64
}

type TitleMatch struct {
	ID     int
	Name   string
	TMDBID int64
	Type   string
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

func (c *Connector) Name() string { return "watchmode" }

func (c *Connector) Configured() bool { return c.apiKey != "" }

func (c *Connector) FindMovieByTMDBID(ctx context.Context, tmdbID int64) (*TitleMatch, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("WATCHMODE_API_KEY is not configured")
	}
	values := url.Values{}
	values.Set("search_field", "tmdb_movie_id")
	values.Set("search_value", strconv.FormatInt(tmdbID, 10))

	var payload struct {
		TitleResults []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
			Type string `json:"type"`
			TMDB int64  `json:"tmdb_id"`
		} `json:"title_results"`
	}
	if err := c.getJSON(ctx, "/search/", values, &payload); err != nil {
		return nil, err
	}
	if len(payload.TitleResults) == 0 {
		return nil, nil
	}
	item := payload.TitleResults[0]
	return &TitleMatch{
		ID:     item.ID,
		Name:   item.Name,
		TMDBID: item.TMDB,
		Type:   item.Type,
	}, nil
}

func (c *Connector) ListTitleSources(ctx context.Context, watchmodeTitleID int, region string) ([]AvailabilitySource, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("WATCHMODE_API_KEY is not configured")
	}
	if region == "" {
		region = "US"
	}
	values := url.Values{}
	values.Set("regions", region)

	path := fmt.Sprintf("/title/%d/sources/", watchmodeTitleID)
	var payload []struct {
		SourceID int      `json:"source_id"`
		Name     string   `json:"name"`
		Type     string   `json:"type"`
		Region   string   `json:"region"`
		WebURL   string   `json:"web_url"`
		Format   string   `json:"format"`
		Price    *float64 `json:"price"`
	}
	if err := c.getJSON(ctx, path, values, &payload); err != nil {
		return nil, err
	}

	out := make([]AvailabilitySource, 0, len(payload))
	for _, item := range payload {
		if strings.TrimSpace(item.WebURL) == "" {
			continue
		}
		// Prefer subscription / free over ads noise when possible, but keep rent/buy too.
		out = append(out, AvailabilitySource{
			SourceID: item.SourceID,
			Name:     item.Name,
			Type:     item.Type,
			Region:   item.Region,
			WebURL:   item.WebURL,
			Format:   item.Format,
			Price:    item.Price,
		})
	}
	return out, nil
}

func (c *Connector) getJSON(ctx context.Context, path string, values url.Values, dest any) error {
	if values == nil {
		values = url.Values{}
	}
	values.Set("apiKey", c.apiKey)
	endpoint := c.baseURL + path
	if strings.Contains(endpoint, "?") {
		endpoint += "&" + values.Encode()
	} else {
		endpoint += "?" + values.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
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
		return fmt.Errorf("watchmode %s returned %d: %s", path, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.Unmarshal(body, dest)
}
