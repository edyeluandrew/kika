package tmdb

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

	"github.com/kika-app/kika/services/api/internal/providers"
)

const (
	defaultBaseURL   = "https://api.themoviedb.org/3"
	imageBaseURL     = "https://image.tmdb.org/t/p"
	posterSize       = "w500"
	backdropSize     = "w1280"
	httpTimeout      = 20 * time.Second
	// ~20 results/page → 25 pages ≈ 500 titles per sync batch.
	defaultPageLimit = 25
)

type Connector struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	pages      int
}

func NewConnector(apiKey string) *Connector {
	return &Connector{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: httpTimeout,
		},
		pages: defaultPageLimit,
	}
}

func (c *Connector) Name() string { return "tmdb" }

func (c *Connector) APIKey() string { return c.apiKey }

func (c *Connector) FetchChanges(ctx context.Context, cursor string) ([]providers.ImportedMovie, string, error) {
	if c.apiKey == "" {
		return nil, cursor, fmt.Errorf("TMDB_API_KEY is not configured")
	}

	listPath, startPage := parseTMDBCursor(cursor)
	var all []providers.ImportedMovie
	lastPage := startPage

	for page := startPage; page < startPage+c.pages; page++ {
		movies, totalPages, err := c.fetchListPage(ctx, listPath, page)
		if err != nil {
			return all, formatTMDBCursor(listPath, page), err
		}
		all = append(all, movies...)
		lastPage = page
		if page >= totalPages {
			// Rotate to the next TMDB list so bulk seed keeps growing.
			nextPath := nextTMDBList(listPath)
			if nextPath == listPath {
				return all, formatTMDBCursor(listPath, page), nil
			}
			return all, formatTMDBCursor(nextPath, 1), nil
		}
	}

	return all, formatTMDBCursor(listPath, lastPage+1), nil
}

func parseTMDBCursor(cursor string) (listPath string, page int) {
	listPath = "/movie/popular"
	page = 1
	cursor = strings.TrimSpace(cursor)
	if cursor == "" {
		return listPath, page
	}
	parts := strings.Split(cursor, ":")
	if len(parts) == 1 {
		if parsed, err := strconv.Atoi(parts[0]); err == nil && parsed > 0 {
			return listPath, parsed
		}
		return listPath, 1
	}
	switch parts[0] {
	case "popular":
		listPath = "/movie/popular"
	case "top_rated":
		listPath = "/movie/top_rated"
	case "now_playing":
		listPath = "/movie/now_playing"
	case "upcoming":
		listPath = "/movie/upcoming"
	case "discover":
		listPath = "/discover/movie"
	}
	if parsed, err := strconv.Atoi(parts[1]); err == nil && parsed > 0 {
		page = parsed
	}
	return listPath, page
}

func formatTMDBCursor(listPath string, page int) string {
	name := "popular"
	switch listPath {
	case "/movie/top_rated":
		name = "top_rated"
	case "/movie/now_playing":
		name = "now_playing"
	case "/movie/upcoming":
		name = "upcoming"
	case "/discover/movie":
		name = "discover"
	}
	return fmt.Sprintf("%s:%d", name, page)
}

func nextTMDBList(listPath string) string {
	switch listPath {
	case "/movie/popular":
		return "/movie/top_rated"
	case "/movie/top_rated":
		return "/movie/now_playing"
	case "/movie/now_playing":
		return "/movie/upcoming"
	case "/movie/upcoming":
		return "/discover/movie"
	default:
		return "/discover/movie"
	}
}

func (c *Connector) fetchListPage(ctx context.Context, listPath string, page int) ([]providers.ImportedMovie, int, error) {
	var payload struct {
		Page       int         `json:"page"`
		TotalPages int         `json:"total_pages"`
		Results    []tmdbMovie `json:"results"`
	}
	values := url.Values{}
	values.Set("page", strconv.Itoa(page))
	if listPath == "/discover/movie" {
		values.Set("sort_by", "popularity.desc")
		values.Set("include_adult", "false")
		values.Set("language", "en-US")
	}
	if err := c.getJSON(ctx, listPath, values, &payload); err != nil {
		return nil, 0, err
	}

	out := make([]providers.ImportedMovie, 0, len(payload.Results))
	for _, item := range payload.Results {
		out = append(out, mapMovie(item))
	}
	return out, payload.TotalPages, nil
}

func (c *Connector) fetchPopularPage(ctx context.Context, page int) ([]providers.ImportedMovie, int, error) {
	return c.fetchListPage(ctx, "/movie/popular", page)
}

func (c *Connector) FetchMovie(ctx context.Context, providerContentID string) (*providers.ImportedMovie, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("TMDB_API_KEY is not configured")
	}

	path := fmt.Sprintf("/movie/%s", url.PathEscape(providerContentID))
	var raw tmdbMovie
	if err := c.getJSON(ctx, path, url.Values{}, &raw); err != nil {
		return nil, err
	}

	movie := mapMovie(raw)
	return &movie, nil
}

func (c *Connector) VerifySource(ctx context.Context, providerContentID string) (*providers.SourceVerification, error) {
	movie, err := c.FetchMovie(ctx, providerContentID)
	if err != nil {
		return &providers.SourceVerification{
			ProviderContentID: providerContentID,
			Status:            "FAILED",
			CheckedAt:         time.Now().UTC(),
			FailureReason:     err.Error(),
		}, nil
	}

	return &providers.SourceVerification{
		ProviderContentID: movie.ProviderContentID,
		Embeddable:        false,
		Public:            true,
		Status:            "METADATA_ONLY",
		CheckedAt:         time.Now().UTC(),
	}, nil
}

func (c *Connector) CheckAvailability(ctx context.Context, providerContentID string, countryCode string) (bool, error) {
	// TMDB is metadata-only in Phase 3.
	_, err := c.FetchMovie(ctx, providerContentID)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (c *Connector) FetchGenres(ctx context.Context) ([]tmdbGenre, error) {
	var payload struct {
		Genres []tmdbGenre `json:"genres"`
	}
	if err := c.getJSON(ctx, "/genre/movie/list", url.Values{}, &payload); err != nil {
		return nil, err
	}
	return payload.Genres, nil
}

// RegionProviders holds JustWatch-powered availability for one country.
type RegionProviders struct {
	Region string
	Link   string
	Items  []ProviderOffer
}

// ProviderOffer is a flatrate/rent/buy/free offer on a streaming service.
type ProviderOffer struct {
	ProviderID   int
	ProviderName string
	LogoPath     string
	OfferType    string // stream | rent | buy | free
}

type tmdbProviderEntry struct {
	LogoPath        string `json:"logo_path"`
	ProviderID      int    `json:"provider_id"`
	ProviderName    string `json:"provider_name"`
	DisplayPriority int    `json:"display_priority"`
}

// FetchMovieWatchProviders returns availability by country for a TMDB movie id.
func (c *Connector) FetchMovieWatchProviders(ctx context.Context, tmdbID int64) ([]RegionProviders, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("TMDB_API_KEY is not configured")
	}
	path := fmt.Sprintf("/movie/%d/watch/providers", tmdbID)
	var payload struct {
		Results map[string]struct {
			Link     string              `json:"link"`
			Flatrate []tmdbProviderEntry `json:"flatrate"`
			Rent     []tmdbProviderEntry `json:"rent"`
			Buy      []tmdbProviderEntry `json:"buy"`
			Free     []tmdbProviderEntry `json:"free"`
		} `json:"results"`
	}
	if err := c.getJSON(ctx, path, url.Values{}, &payload); err != nil {
		return nil, err
	}

	out := make([]RegionProviders, 0)
	for region, block := range payload.Results {
		items := make([]ProviderOffer, 0)
		appendOffers := func(list []tmdbProviderEntry, offerType string) {
			for _, item := range list {
				items = append(items, ProviderOffer{
					ProviderID:   item.ProviderID,
					ProviderName: item.ProviderName,
					LogoPath:     item.LogoPath,
					OfferType:    offerType,
				})
			}
		}
		appendOffers(block.Flatrate, "stream")
		appendOffers(block.Free, "free")
		appendOffers(block.Rent, "rent")
		appendOffers(block.Buy, "buy")
		if len(items) == 0 && strings.TrimSpace(block.Link) == "" {
			continue
		}
		out = append(out, RegionProviders{
			Region: strings.ToUpper(region),
			Link:   strings.TrimSpace(block.Link),
			Items:  items,
		})
	}
	return out, nil
}

func (c *Connector) getJSON(ctx context.Context, path string, values url.Values, dest any) error {
	if values == nil {
		values = url.Values{}
	}
	values.Set("api_key", c.apiKey)

	endpoint := c.baseURL + path + "?" + values.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("tmdb %s returned %d: %s", path, res.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("decode tmdb response: %w", err)
	}
	return nil
}

type tmdbGenre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type tmdbMovie struct {
	ID               int64   `json:"id"`
	Title            string  `json:"title"`
	OriginalTitle    string  `json:"original_title"`
	Overview         string  `json:"overview"`
	ReleaseDate      string  `json:"release_date"`
	Runtime          int     `json:"runtime"`
	PosterPath       string  `json:"poster_path"`
	BackdropPath     string  `json:"backdrop_path"`
	Popularity       float64 `json:"popularity"`
	VoteAverage      float64 `json:"vote_average"`
	VoteCount        int     `json:"vote_count"`
	OriginalLanguage string  `json:"original_language"`
	GenreIDs         []int   `json:"genre_ids"`
	Genres           []tmdbGenre `json:"genres"`
	IMDBID           string  `json:"imdb_id"`
}

func mapMovie(raw tmdbMovie) providers.ImportedMovie {
	year := 0
	if len(raw.ReleaseDate) >= 4 {
		if parsed, err := strconv.Atoi(raw.ReleaseDate[:4]); err == nil {
			year = parsed
		}
	}

	tmdbID := raw.ID
	var imdb *string
	if strings.TrimSpace(raw.IMDBID) != "" {
		value := strings.TrimSpace(raw.IMDBID)
		imdb = &value
	}

	genreIDs := raw.GenreIDs
	genreNames := make([]string, 0, len(raw.Genres))
	if len(raw.Genres) > 0 {
		genreIDs = make([]int, 0, len(raw.Genres))
		for _, g := range raw.Genres {
			genreIDs = append(genreIDs, g.ID)
			genreNames = append(genreNames, g.Name)
		}
	}

	return providers.ImportedMovie{
		Provider:          "tmdb",
		ProviderContentID: strconv.FormatInt(raw.ID, 10),
		Title:             strings.TrimSpace(raw.Title),
		OriginalTitle:     strings.TrimSpace(raw.OriginalTitle),
		Description:       strings.TrimSpace(raw.Overview),
		ReleaseYear:       year,
		DurationSeconds:   raw.Runtime * 60,
		PosterURL:         imageURL(raw.PosterPath, posterSize),
		BackdropURL:       imageURL(raw.BackdropPath, backdropSize),
		TMDBID:            &tmdbID,
		IMDbID:            imdb,
		PlaybackMode:      "UNAVAILABLE",
		EmbeddingAllowed:  false,
		SyncSupported:     false,
		Popularity:        raw.Popularity,
		VoteAverage:       raw.VoteAverage,
		VoteCount:         raw.VoteCount,
		OriginalLanguage:  raw.OriginalLanguage,
		GenreTMDBIDs:      genreIDs,
		GenreNames:        genreNames,
	}
}

func imageURL(path, size string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http") {
		return path
	}
	return fmt.Sprintf("%s/%s%s", imageBaseURL, size, path)
}
