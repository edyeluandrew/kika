package catalogue

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kika-app/kika/services/api/internal/database/sqlc"
)

// defaultEastAfricaRegions — TMDB/JustWatch regions most relevant to Kika.
var defaultEastAfricaRegions = []string{"UG", "KE", "TZ", "ZA", "NG"}

// SyncTMDBWatchProviders attaches EXTERNAL "where to watch" links from TMDB
// (JustWatch data) for East African and nearby regions.
func (s *Service) SyncTMDBWatchProviders(ctx context.Context, regions []string, limit int) (*SyncResult, error) {
	if strings.TrimSpace(s.tmdb.APIKey()) == "" {
		return nil, fmt.Errorf("TMDB_API_KEY is not configured")
	}
	if limit <= 0 || limit > 150 {
		limit = 60
	}
	regions = normalizeRegions(regions)

	provider, err := s.queries.GetProviderByCode(ctx, "tmdb")
	if err != nil {
		return nil, fmt.Errorf("tmdb provider missing: %w", err)
	}

	run, err := s.queries.CreateProviderSyncRun(ctx, provider.ID)
	if err != nil {
		return nil, err
	}

	movies, err := s.queries.ListMoviesNeedingTMDBProviders(ctx, int32(limit))
	if err != nil {
		_, _ = s.queries.FinishProviderSyncRun(ctx, sqlc.FinishProviderSyncRunParams{
			ID: run.ID, Status: "FAILED", Message: ptr(err.Error()),
		})
		return nil, err
	}

	imported := 0
	updated := 0
	errorsCount := 0

	for _, movie := range movies {
		if movie.TmdbID == nil {
			continue
		}
		n, err := s.upsertTMDBProvidersForMovie(ctx, provider.ID, movie.ID, *movie.TmdbID, regions)
		if err != nil {
			errorsCount++
			continue
		}
		if n > 0 {
			updated++
			imported += n
		}
	}

	message := fmt.Sprintf(
		"TMDB where-to-watch: %d titles, %d links (%s)",
		updated, imported, strings.Join(regions, ","),
	)
	status := "SUCCESS"
	if errorsCount > 0 {
		status = "PARTIAL"
	}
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

// EnsureTMDBWatchProviders fills missing EXTERNAL TMDB links for one movie (lazy).
func (s *Service) EnsureTMDBWatchProviders(ctx context.Context, movieID uuid.UUID, tmdbID int64) error {
	if strings.TrimSpace(s.tmdb.APIKey()) == "" || tmdbID <= 0 {
		return nil
	}
	provider, err := s.queries.GetProviderByCode(ctx, "tmdb")
	if err != nil {
		return nil
	}

	// Already has any TMDB EXTERNAL link?
	sources, err := s.queries.ListMovieSources(ctx, sqlc.ListMovieSourcesParams{
		MovieID:            toPgUUID(movieID),
		IncludeUnpublished: nil,
	})
	if err == nil {
		for _, src := range sources {
			if src.ProviderCode == "tmdb" && src.PlaybackMode == "EXTERNAL" {
				return nil
			}
		}
	}

	_, err = s.upsertTMDBProvidersForMovie(ctx, provider.ID, toPgUUID(movieID), tmdbID, defaultEastAfricaRegions)
	return err
}

func (s *Service) upsertTMDBProvidersForMovie(
	ctx context.Context,
	providerID pgtype.UUID,
	movieID pgtype.UUID,
	tmdbID int64,
	regions []string,
) (int, error) {
	allRegions, err := s.tmdb.FetchMovieWatchProviders(ctx, tmdbID)
	if err != nil {
		return 0, err
	}

	wanted := map[string]struct{}{}
	for _, r := range regions {
		wanted[r] = struct{}{}
	}

	wrote := 0
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	for _, regionBlock := range allRegions {
		if _, ok := wanted[regionBlock.Region]; !ok {
			continue
		}
		// Cap stream/free first for UI clarity.
		offers := regionBlock.Items
		if len(offers) == 0 && regionBlock.Link != "" {
			// Region has a JustWatch page but no structured offers — still store the link.
			title := fmt.Sprintf("Where to watch · %s", regionBlock.Region)
			contentID := fmt.Sprintf("tmdb:%d:%s:page", tmdbID, regionBlock.Region)
			link := regionBlock.Link
			if _, upsertErr := s.queries.UpsertMovieSource(ctx, sqlc.UpsertMovieSourceParams{
				MovieID:                  movieID,
				ProviderID:               providerID,
				ProviderContentID:        contentID,
				PlaybackMode:             "EXTERNAL",
				EmbedUrl:                 nil,
				ExternalUrl:              &link,
				EmbeddingAllowed:         false,
				SynchronizationSupported: false,
				Verified:                 true,
				VerificationStatus:       "PUBLISHED",
				SourceTitle:              &title,
				ChannelID:                nil,
				LastVerifiedAt:           now,
			}); upsertErr == nil {
				wrote++
			}
			continue
		}

		perRegion := 0
		for _, offer := range offers {
			if perRegion >= 8 {
				break
			}
			// Prefer subscription/free over rent/buy for default list space.
			if offer.OfferType != "stream" && offer.OfferType != "free" {
				if perRegion >= 4 {
					continue
				}
			}
			link := regionBlock.Link
			if link == "" {
				link = fmt.Sprintf("https://www.themoviedb.org/movie/%d/watch?locale=%s", tmdbID, regionBlock.Region)
			}
			title := fmt.Sprintf("%s · %s (%s)", offer.ProviderName, regionBlock.Region, offer.OfferType)
			contentID := fmt.Sprintf("tmdb:%d:%s:%d:%s", tmdbID, regionBlock.Region, offer.ProviderID, offer.OfferType)
			if _, upsertErr := s.queries.UpsertMovieSource(ctx, sqlc.UpsertMovieSourceParams{
				MovieID:                  movieID,
				ProviderID:               providerID,
				ProviderContentID:        contentID,
				PlaybackMode:             "EXTERNAL",
				EmbedUrl:                 nil,
				ExternalUrl:              &link,
				EmbeddingAllowed:         false,
				SynchronizationSupported: false,
				Verified:                 true,
				VerificationStatus:       "PUBLISHED",
				SourceTitle:              &title,
				ChannelID:                nil,
				LastVerifiedAt:           now,
			}); upsertErr != nil {
				continue
			}
			wrote++
			perRegion++
		}
	}
	return wrote, nil
}

func normalizeRegions(regions []string) []string {
	if len(regions) == 0 {
		return append([]string{}, defaultEastAfricaRegions...)
	}
	out := make([]string, 0, len(regions))
	seen := map[string]struct{}{}
	for _, r := range regions {
		code := strings.ToUpper(strings.TrimSpace(r))
		if len(code) != 2 {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	if len(out) == 0 {
		return append([]string{}, defaultEastAfricaRegions...)
	}
	return out
}
