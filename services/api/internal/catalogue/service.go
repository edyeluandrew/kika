package catalogue

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kika-app/kika/services/api/internal/database/sqlc"
	"github.com/kika-app/kika/services/api/internal/providers"
	"github.com/kika-app/kika/services/api/internal/providers/tmdb"
	"github.com/kika-app/kika/services/api/internal/providers/watchmode"
	"github.com/kika-app/kika/services/api/internal/providers/youtube"
)

type Service struct {
	pool      *pgxpool.Pool
	queries   *sqlc.Queries
	tmdb      *tmdb.Connector
	youtube   *youtube.Connector
	watchmode *watchmode.Connector
	seedMu    sync.Mutex
}

func NewService(pool *pgxpool.Pool, tmdbAPIKey, youtubeAPIKey, watchmodeAPIKey string) *Service {
	return &Service{
		pool:      pool,
		queries:   sqlc.New(pool),
		tmdb:      tmdb.NewConnector(tmdbAPIKey),
		youtube:   youtube.NewConnector(youtubeAPIKey),
		watchmode: watchmode.NewConnector(watchmodeAPIKey),
	}
}

type MovieSummary struct {
	ID           string   `json:"id"`
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	Overview     *string  `json:"overview"`
	ReleaseYear  *int32   `json:"releaseYear"`
	RuntimeSeconds *int32 `json:"runtimeSeconds"`
	PosterURL    *string  `json:"posterUrl"`
	BackdropURL  *string  `json:"backdropUrl"`
	Popularity   float64  `json:"popularity"`
	VoteAverage  float64  `json:"voteAverage"`
	IsPlayable   bool     `json:"isPlayable"`
	Genres       []Genre  `json:"genres,omitempty"`
}

type Genre struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type MovieSource struct {
	ID                 string  `json:"id"`
	ProviderCode       string  `json:"providerCode"`
	ProviderName       string  `json:"providerName"`
	ProviderContentID  string  `json:"providerContentId"`
	PlaybackMode       string  `json:"playbackMode"`
	EmbedURL           *string `json:"embedUrl"`
	ExternalURL        *string `json:"externalUrl"`
	EmbeddingAllowed   bool    `json:"embeddingAllowed"`
	SyncSupported      bool    `json:"synchronizationSupported"`
	Verified           bool    `json:"verified"`
	VerificationStatus string  `json:"verificationStatus"`
	SourceTitle        *string `json:"sourceTitle,omitempty"`
	ChannelID          *string `json:"channelId,omitempty"`
	MovieID            string  `json:"movieId,omitempty"`
	MovieTitle         string  `json:"movieTitle,omitempty"`
	MoviePosterURL     *string `json:"moviePosterUrl,omitempty"`
}

type MovieDetail struct {
	MovieSummary
	OriginalTitle    *string       `json:"originalTitle"`
	TMDBID           *int64        `json:"tmdbId"`
	IMDbID           *string       `json:"imdbId"`
	VoteCount        int32         `json:"voteCount"`
	OriginalLanguage *string       `json:"originalLanguage"`
	Sources          []MovieSource `json:"sources"`
}

type ListFilters struct {
	Search   string
	Genre    string
	Country  string
	Provider string
	Playable *bool
	Sort     string
	Page     int
	Limit    int
}

type ListResult struct {
	Items      []MovieSummary `json:"items"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	Total      int64          `json:"total"`
	TotalPages int            `json:"totalPages"`
}

type SyncResult struct {
	Imported int    `json:"imported"`
	Updated  int    `json:"updated"`
	Errors   int    `json:"errors"`
	Message  string `json:"message"`
}

func (s *Service) ListMovies(ctx context.Context, filters ListFilters) (*ListResult, error) {
	filters = normalizeFilters(filters)

	// First visitors should see movies without pressing a Sync button.
	if filters.Search == "" && filters.Genre == "" && filters.Page <= 1 {
		_ = s.EnsureSeeded(ctx)
	}

	params := sqlc.ListPublishedMoviesParams{
		Search:       optionalSearch(filters.Search),
		GenreSlug:    optionalSearch(filters.Genre),
		Playable:     filters.Playable,
		Country:      optionalCountry(filters.Country),
		ProviderCode: optionalSearch(filters.Provider),
		Sort:         optionalSearch(filters.Sort),
		PageOffset:   int32((filters.Page - 1) * filters.Limit),
		PageLimit:    int32(filters.Limit),
	}

	total, err := s.queries.CountPublishedMovies(ctx, sqlc.CountPublishedMoviesParams{
		Search:       params.Search,
		GenreSlug:    params.GenreSlug,
		Playable:     params.Playable,
		Country:      params.Country,
		ProviderCode: params.ProviderCode,
	})
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.ListPublishedMovies(ctx, params)
	if err != nil {
		return nil, err
	}

	items := make([]MovieSummary, 0, len(rows))
	for _, row := range rows {
		items = append(items, summaryFromRow(row))
	}

	totalPages := int((total + int64(filters.Limit) - 1) / int64(filters.Limit))
	if totalPages < 1 {
		totalPages = 1
	}

	return &ListResult{
		Items:      items,
		Page:       filters.Page,
		Limit:      filters.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) GetMovie(ctx context.Context, id uuid.UUID) (*MovieDetail, error) {
	row, err := s.queries.GetMovieByID(ctx, toPgUUID(id))
	if err != nil {
		if errorsIsNoRows(err) {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}

	genres, err := s.queries.ListMovieGenres(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	sources, err := s.queries.ListMovieSources(ctx, sqlc.ListMovieSourcesParams{
		MovieID:            row.ID,
		IncludeUnpublished: nil,
	})
	if err != nil {
		return nil, err
	}

	// Lazy-load East Africa where-to-watch if none stored yet.
	hasExternalTMDB := false
	for _, src := range sources {
		if src.ProviderCode == "tmdb" && src.PlaybackMode == "EXTERNAL" {
			hasExternalTMDB = true
			break
		}
	}
	if !hasExternalTMDB && row.TmdbID != nil {
		_ = s.EnsureTMDBWatchProviders(ctx, id, *row.TmdbID)
		sources, err = s.queries.ListMovieSources(ctx, sqlc.ListMovieSourcesParams{
			MovieID:            row.ID,
			IncludeUnpublished: nil,
		})
		if err != nil {
			return nil, err
		}
	}

	summary := MovieSummary{
		ID:             uuidString(row.ID),
		Slug:           row.Slug,
		Title:          row.Title,
		Overview:       row.Overview,
		ReleaseYear:    row.ReleaseYear,
		RuntimeSeconds: row.RuntimeSeconds,
		PosterURL:      row.PosterUrl,
		BackdropURL:    row.BackdropUrl,
		Popularity:     row.Popularity,
		VoteAverage:    row.VoteAverage,
		IsPlayable:     row.IsPlayable,
		Genres:         mapGenres(genres),
	}

	mappedSources := make([]MovieSource, 0, len(sources))
	for _, src := range sources {
		mappedSources = append(mappedSources, MovieSource{
			ID:                 uuidString(src.ID),
			ProviderCode:       src.ProviderCode,
			ProviderName:       src.ProviderName,
			ProviderContentID:  src.ProviderContentID,
			PlaybackMode:       src.PlaybackMode,
			EmbedURL:           src.EmbedUrl,
			ExternalURL:        src.ExternalUrl,
			EmbeddingAllowed:   src.EmbeddingAllowed,
			SyncSupported:      src.SynchronizationSupported,
			Verified:           src.Verified,
			VerificationStatus: src.VerificationStatus,
			SourceTitle:        src.SourceTitle,
			ChannelID:          src.ChannelID,
		})
	}

	return &MovieDetail{
		MovieSummary:     summary,
		OriginalTitle:    row.OriginalTitle,
		TMDBID:           row.TmdbID,
		IMDbID:           row.ImdbID,
		VoteCount:        row.VoteCount,
		OriginalLanguage: row.OriginalLanguage,
		Sources:          mappedSources,
	}, nil
}

func (s *Service) ListGenres(ctx context.Context) ([]Genre, error) {
	rows, err := s.queries.ListGenres(ctx)
	if err != nil {
		return nil, err
	}
	return mapGenres(rows), nil
}

func (s *Service) SyncTMDB(ctx context.Context) (*SyncResult, error) {
	provider, err := s.queries.GetProviderByCode(ctx, "tmdb")
	if err != nil {
		return nil, fmt.Errorf("tmdb provider missing: %w", err)
	}

	run, err := s.queries.CreateProviderSyncRun(ctx, provider.ID)
	if err != nil {
		return nil, err
	}

	genres, err := s.tmdb.FetchGenres(ctx)
	if err != nil {
		_, _ = s.queries.FinishProviderSyncRun(ctx, sqlc.FinishProviderSyncRunParams{
			ID:            run.ID,
			Status:        "FAILED",
			ImportedCount: 0,
			UpdatedCount:  0,
			ErrorCount:    1,
			Message:       ptr(err.Error()),
		})
		return nil, err
	}

	genreIDs := map[int]pgtype.UUID{}
	for _, genre := range genres {
		row, upsertErr := s.queries.UpsertGenreByTMDBID(ctx, sqlc.UpsertGenreByTMDBIDParams{
			TmdbID: ptrInt32(int32(genre.ID)),
			Slug:   genreSlug(genre.Name),
			Name:   genre.Name,
		})
		if upsertErr != nil {
			continue
		}
		genreIDs[genre.ID] = row.ID
	}

	cursor := "1"
	if existing, cursorErr := s.queries.GetProviderSyncCursor(ctx, provider.ID); cursorErr == nil && strings.TrimSpace(existing.CursorValue) != "" {
		cursor = strings.TrimSpace(existing.CursorValue)
	}

	importedMovies, nextCursor, err := s.tmdb.FetchChanges(ctx, cursor)
	if err != nil && len(importedMovies) == 0 {
		_, _ = s.queries.FinishProviderSyncRun(ctx, sqlc.FinishProviderSyncRunParams{
			ID:            run.ID,
			Status:        "FAILED",
			ImportedCount: 0,
			UpdatedCount:  0,
			ErrorCount:    1,
			Message:       ptr(err.Error()),
		})
		return nil, err
	}

	imported := 0
	updated := 0
	errorsCount := 0

	for _, movie := range importedMovies {
		beforeCount, _ := s.queries.CountMovies(ctx)
		if err := s.upsertImportedMovie(ctx, movie, genreIDs); err != nil {
			errorsCount++
			continue
		}
		afterCount, _ := s.queries.CountMovies(ctx)
		if afterCount > beforeCount {
			imported++
		} else {
			updated++
		}
	}

	status := "SUCCESS"
	message := fmt.Sprintf("Synced %d movies from TMDB", imported+updated)
	if errorsCount > 0 {
		status = "PARTIAL"
		message = fmt.Sprintf("%s (%d errors)", message, errorsCount)
	}

	_, _ = s.queries.UpsertProviderSyncCursor(ctx, sqlc.UpsertProviderSyncCursorParams{
		ProviderID:  provider.ID,
		CursorValue: nextCursor,
		LastStatus:  status,
		LastError:   nil,
	})
	_, _ = s.queries.FinishProviderSyncRun(ctx, sqlc.FinishProviderSyncRunParams{
		ID:            run.ID,
		Status:        status,
		ImportedCount: int32(imported),
		UpdatedCount:  int32(updated),
		ErrorCount:    int32(errorsCount),
		Message:       &message,
	})

	return &SyncResult{
		Imported: imported,
		Updated:  updated,
		Errors:   errorsCount,
		Message:  message,
	}, nil
}

func (s *Service) EnsureSeeded(ctx context.Context) error {
	if strings.TrimSpace(s.tmdb.APIKey()) == "" {
		return nil
	}

	count, err := s.queries.CountMovies(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	s.seedMu.Lock()
	defer s.seedMu.Unlock()

	count, err = s.queries.CountMovies(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	_, err = s.SyncTMDB(ctx)
	return err
}

// BulkPopulateCatalogue grows the TMDB catalogue in the background until target size.
func (s *Service) BulkPopulateCatalogue(ctx context.Context) (*SyncResult, error) {
	if strings.TrimSpace(s.tmdb.APIKey()) == "" {
		return &SyncResult{Message: "TMDB_API_KEY is not configured"}, nil
	}

	const targetCatalogueSize int64 = 2200
	const maxBatches = 12

	s.seedMu.Lock()
	defer s.seedMu.Unlock()

	count, err := s.queries.CountMovies(ctx)
	if err != nil {
		return nil, err
	}

	if count < 150 {
		if provider, providerErr := s.queries.GetProviderByCode(ctx, "tmdb"); providerErr == nil {
			_, _ = s.queries.UpsertProviderSyncCursor(ctx, sqlc.UpsertProviderSyncCursorParams{
				ProviderID:  provider.ID,
				CursorValue: "popular:1",
				LastStatus:  "RESET",
				LastError:   nil,
			})
		}
	}

	totalImported := 0
	totalUpdated := 0
	totalErrors := 0
	for batch := 0; batch < maxBatches && count < targetCatalogueSize; batch++ {
		result, syncErr := s.SyncTMDB(ctx)
		if syncErr != nil {
			return nil, syncErr
		}
		totalImported += result.Imported
		totalUpdated += result.Updated
		totalErrors += result.Errors
		if result.Imported+result.Updated == 0 {
			break
		}
		count, err = s.queries.CountMovies(ctx)
		if err != nil {
			return nil, err
		}
	}

	return &SyncResult{
		Imported: totalImported,
		Updated:  totalUpdated,
		Errors:   totalErrors,
		Message:  fmt.Sprintf("Catalogue now has %d movies (imported %d, updated %d)", count, totalImported, totalUpdated),
	}, nil
}

func (s *Service) upsertImportedMovie(ctx context.Context, movie providers.ImportedMovie, genreIDs map[int]pgtype.UUID) error {
	if movie.TMDBID == nil {
		return fmt.Errorf("missing tmdb id")
	}

	var releaseYear *int32
	if movie.ReleaseYear > 0 {
		year := int32(movie.ReleaseYear)
		releaseYear = &year
	}
	var runtime *int32
	if movie.DurationSeconds > 0 {
		seconds := int32(movie.DurationSeconds)
		runtime = &seconds
	}

	row, err := s.queries.UpsertMovieByTMDBID(ctx, sqlc.UpsertMovieByTMDBIDParams{
		Slug:             slugify(movie.Title, movie.ReleaseYear, *movie.TMDBID),
		Title:            movie.Title,
		OriginalTitle:    optionalNonEmpty(movie.OriginalTitle),
		Overview:         optionalNonEmpty(movie.Description),
		ReleaseYear:      releaseYear,
		RuntimeSeconds:   runtime,
		TmdbID:           movie.TMDBID,
		ImdbID:           movie.IMDbID,
		PosterUrl:        optionalNonEmpty(movie.PosterURL),
		BackdropUrl:      optionalNonEmpty(movie.BackdropURL),
		IsPublished:      true,
		Popularity:       movie.Popularity,
		VoteAverage:      movie.VoteAverage,
		VoteCount:        int32(movie.VoteCount),
		OriginalLanguage: optionalNonEmpty(movie.OriginalLanguage),
	})
	if err != nil {
		return err
	}

	if err := s.queries.ReplaceMovieGenres(ctx, row.ID); err != nil {
		return err
	}
	for _, genreTMDBID := range movie.GenreTMDBIDs {
		genreID, ok := genreIDs[genreTMDBID]
		if !ok {
			continue
		}
		if err := s.queries.InsertMovieGenre(ctx, sqlc.InsertMovieGenreParams{
			MovieID: row.ID,
			GenreID: genreID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func normalizeFilters(filters ListFilters) ListFilters {
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.Limit < 1 || filters.Limit > 50 {
		filters.Limit = 20
	}
	filters.Search = strings.TrimSpace(filters.Search)
	filters.Genre = strings.ToLower(strings.TrimSpace(filters.Genre))
	filters.Country = strings.ToUpper(strings.TrimSpace(filters.Country))
	filters.Provider = strings.ToLower(strings.TrimSpace(filters.Provider))
	filters.Sort = strings.ToLower(strings.TrimSpace(filters.Sort))
	if filters.Sort == "" {
		filters.Sort = "popular"
	}
	return filters
}

func summaryFromRow(row sqlc.ListPublishedMoviesRow) MovieSummary {
	return MovieSummary{
		ID:             uuidString(row.ID),
		Slug:           row.Slug,
		Title:          row.Title,
		Overview:       row.Overview,
		ReleaseYear:    row.ReleaseYear,
		RuntimeSeconds: row.RuntimeSeconds,
		PosterURL:      row.PosterUrl,
		BackdropURL:    row.BackdropUrl,
		Popularity:     row.Popularity,
		VoteAverage:    row.VoteAverage,
		IsPlayable:     row.IsPlayable,
	}
}

func mapGenres(rows []sqlc.Genre) []Genre {
	out := make([]Genre, 0, len(rows))
	for _, row := range rows {
		out = append(out, Genre{
			ID:   uuidString(row.ID),
			Slug: row.Slug,
			Name: row.Name,
		})
	}
	return out
}

func optionalSearch(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	v := strings.TrimSpace(value)
	return &v
}

func optionalCountry(value string) *string {
	if len(value) != 2 {
		return nil
	}
	return &value
}

func optionalNonEmpty(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func ptr(value string) *string { return &value }

func ptrInt32(value int32) *int32 { return &value }

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func uuidString(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return uuid.UUID(id.Bytes).String()
}

func errorsIsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
