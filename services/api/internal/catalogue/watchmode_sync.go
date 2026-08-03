package catalogue

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kika-app/kika/services/api/internal/database/sqlc"
)

// SyncWatchmodeAvailability auto-attaches authentic EXTERNAL watch links
// (Netflix, Prime, etc.) for catalogue titles — no per-movie admin work.
func (s *Service) SyncWatchmodeAvailability(ctx context.Context, region string, limit int) (*SyncResult, error) {
	if !s.watchmode.Configured() {
		return nil, fmt.Errorf("WATCHMODE_API_KEY is not configured")
	}
	if region == "" {
		region = "US"
	}
	if limit <= 0 || limit > 100 {
		limit = 40
	}

	provider, err := s.queries.GetProviderByCode(ctx, "watchmode")
	if err != nil {
		return nil, fmt.Errorf("watchmode provider missing: %w", err)
	}

	run, err := s.queries.CreateProviderSyncRun(ctx, provider.ID)
	if err != nil {
		return nil, err
	}

	movies, err := s.queries.ListMoviesNeedingAvailability(ctx, int32(limit))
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
		match, findErr := s.watchmode.FindMovieByTMDBID(ctx, *movie.TmdbID)
		if findErr != nil {
			errorsCount++
			continue
		}
		if match == nil {
			continue
		}
		sources, srcErr := s.watchmode.ListTitleSources(ctx, match.ID, region)
		if srcErr != nil {
			errorsCount++
			continue
		}

		wrote := 0
		for _, source := range sources {
			if wrote >= 5 {
				break
			}
			if source.Type != "sub" && source.Type != "free" && source.Type != "rent" && source.Type != "buy" {
				continue
			}
			contentID := fmt.Sprintf("%d:%d:%s", match.ID, source.SourceID, strings.ToLower(source.Region))
			external := source.WebURL
			title := fmt.Sprintf("%s (%s)", source.Name, source.Type)
			_, upsertErr := s.queries.UpsertMovieSource(ctx, sqlc.UpsertMovieSourceParams{
				MovieID:                  movie.ID,
				ProviderID:               provider.ID,
				ProviderContentID:        contentID,
				PlaybackMode:             "EXTERNAL",
				EmbedUrl:                 nil,
				ExternalUrl:              &external,
				EmbeddingAllowed:         false,
				SynchronizationSupported: false,
				Verified:                 true,
				VerificationStatus:       "PUBLISHED",
				SourceTitle:              &title,
				ChannelID:                nil,
				LastVerifiedAt:           pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
			})
			if upsertErr != nil {
				errorsCount++
				continue
			}
			wrote++
			imported++
		}
		if wrote > 0 {
			updated++
		}
	}

	message := fmt.Sprintf("Attached Watchmode links for %d titles (%d source rows)", updated, imported)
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
