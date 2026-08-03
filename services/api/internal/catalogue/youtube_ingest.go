package catalogue

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kika-app/kika/services/api/internal/database/sqlc"
	"github.com/kika-app/kika/services/api/internal/providers/youtube"
)

type YouTubeChannelDTO struct {
	ID                string  `json:"id"`
	YouTubeChannelID  string  `json:"youtubeChannelId"`
	Title             string  `json:"title"`
	UploadsPlaylistID *string `json:"uploadsPlaylistId,omitempty"`
	IsApproved        bool    `json:"isApproved"`
	LastIngestedAt    *string `json:"lastIngestedAt,omitempty"`
}

type IngestResult struct {
	Matched  int    `json:"matched"`
	Skipped  int    `json:"skipped"`
	Errors   int    `json:"errors"`
	Message  string `json:"message"`
}

func (s *Service) ListYouTubeChannels(ctx context.Context) ([]YouTubeChannelDTO, error) {
	rows, err := s.queries.ListYouTubeChannels(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]YouTubeChannelDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapYouTubeChannel(row))
	}
	return out, nil
}

func (s *Service) AddYouTubeChannel(ctx context.Context, channelRef, title string) (*YouTubeChannelDTO, error) {
	channelID, resolvedTitle, uploadsPlaylistID, err := s.youtube.ResolveChannel(ctx, channelRef)
	if err != nil {
		// Allow storing raw channel IDs when API key is missing (manual attach still works).
		if !s.youtube.Configured() {
			channelID = youtube.ParseChannelID(channelRef)
			if channelID == "" {
				return nil, err
			}
			if strings.TrimSpace(title) == "" {
				title = channelID
			}
			resolvedTitle = title
		} else {
			return nil, err
		}
	}
	if strings.TrimSpace(title) != "" {
		resolvedTitle = strings.TrimSpace(title)
	}

	var uploads *string
	if uploadsPlaylistID != "" {
		uploads = &uploadsPlaylistID
	}

	row, err := s.queries.UpsertYouTubeChannel(ctx, sqlc.UpsertYouTubeChannelParams{
		YoutubeChannelID:  channelID,
		Title:             resolvedTitle,
		UploadsPlaylistID: uploads,
		IsApproved:        true,
	})
	if err != nil {
		return nil, err
	}
	dto := mapYouTubeChannel(row)
	return &dto, nil
}

func (s *Service) IngestYouTubeChannel(ctx context.Context, channelUUID uuid.UUID) (*IngestResult, error) {
	channel, err := s.queries.GetYouTubeChannelByID(ctx, toPgUUID(channelUUID))
	if err != nil {
		return nil, err
	}
	if !channel.IsApproved {
		return nil, fmt.Errorf("channel is not approved")
	}

	uploadsID := ""
	if channel.UploadsPlaylistID != nil {
		uploadsID = *channel.UploadsPlaylistID
	}
	if uploadsID == "" {
		_, _, uploadsID, err = s.youtube.ResolveChannel(ctx, channel.YoutubeChannelID)
		if err != nil {
			return nil, err
		}
	}

	videos, err := s.youtube.ListUploads(ctx, uploadsID, 25)
	if err != nil {
		return nil, err
	}

	provider, err := s.queries.GetProviderByCode(ctx, "youtube")
	if err != nil {
		return nil, fmt.Errorf("youtube provider missing: %w", err)
	}

	matched := 0
	skipped := 0
	errorsCount := 0

	for _, video := range videos {
		movieID, ok := s.matchMovieForVideo(ctx, video.Title)
		if !ok {
			skipped++
			continue
		}
		if err := s.upsertPendingYouTubeSource(ctx, provider.ID, movieID, video); err != nil {
			errorsCount++
			continue
		}
		matched++
	}

	uploadsPtr := &uploadsID
	_, _ = s.queries.MarkYouTubeChannelIngested(ctx, sqlc.MarkYouTubeChannelIngestedParams{
		ID:                channel.ID,
		UploadsPlaylistID: uploadsPtr,
	})

	return &IngestResult{
		Matched: matched,
		Skipped: skipped,
		Errors:  errorsCount,
		Message: fmt.Sprintf("Matched %d videos to catalogue titles (%d skipped)", matched, skipped),
	}, nil
}

func (s *Service) AttachYouTubeSource(ctx context.Context, movieID uuid.UUID, videoRef string) (*MovieSource, error) {
	video, err := s.youtube.GetVideo(ctx, videoRef)
	if err != nil {
		return nil, err
	}

	provider, err := s.queries.GetProviderByCode(ctx, "youtube")
	if err != nil {
		return nil, fmt.Errorf("youtube provider missing: %w", err)
	}

	if err := s.upsertPendingYouTubeSource(ctx, provider.ID, toPgUUID(movieID), *video); err != nil {
		return nil, err
	}

	include := true
	sources, err := s.queries.ListMovieSources(ctx, sqlc.ListMovieSourcesParams{
		MovieID:            toPgUUID(movieID),
		IncludeUnpublished: &include,
	})
	if err != nil {
		return nil, err
	}
	for _, src := range sources {
		if src.ProviderContentID == video.ID {
			out := MovieSource{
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
				MovieID:            movieID.String(),
			}
			return &out, nil
		}
	}
	return nil, fmt.Errorf("attached source not found")
}

func (s *Service) ListPendingSources(ctx context.Context, page, limit int) ([]MovieSource, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 20
	}
	total, err := s.queries.CountPendingMovieSources(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.queries.ListPendingMovieSources(ctx, sqlc.ListPendingMovieSourcesParams{
		PageLimit:  int32(limit),
		PageOffset: int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]MovieSource, 0, len(rows))
	for _, row := range rows {
		out = append(out, MovieSource{
			ID:                 uuidString(row.ID),
			MovieID:            uuidString(row.MovieID),
			MovieTitle:         row.MovieTitle,
			MoviePosterURL:     row.MoviePosterUrl,
			ProviderCode:       row.ProviderCode,
			ProviderName:       row.ProviderName,
			ProviderContentID:  row.ProviderContentID,
			PlaybackMode:       row.PlaybackMode,
			EmbedURL:           row.EmbedUrl,
			ExternalURL:        row.ExternalUrl,
			EmbeddingAllowed:   row.EmbeddingAllowed,
			SyncSupported:      row.SynchronizationSupported,
			Verified:           row.Verified,
			VerificationStatus: row.VerificationStatus,
			SourceTitle:        row.SourceTitle,
			ChannelID:          row.ChannelID,
		})
	}
	return out, total, nil
}

func (s *Service) PublishSource(ctx context.Context, sourceID, actorUserID uuid.UUID, note string) (*MovieSource, error) {
	return s.reviewSource(ctx, sourceID, actorUserID, "PUBLISHED", "IN_APP", true, true, true, note)
}

func (s *Service) RejectSource(ctx context.Context, sourceID, actorUserID uuid.UUID, note string) (*MovieSource, error) {
	return s.reviewSource(ctx, sourceID, actorUserID, "REJECTED", "UNAVAILABLE", false, false, false, note)
}

func (s *Service) reviewSource(
	ctx context.Context,
	sourceID, actorUserID uuid.UUID,
	status, playbackMode string,
	verified, embedAllowed, syncSupported bool,
	note string,
) (*MovieSource, error) {
	existing, err := s.queries.GetMovieSourceByID(ctx, toPgUUID(sourceID))
	if err != nil {
		return nil, err
	}

	updated, err := s.queries.UpdateMovieSourceReview(ctx, sqlc.UpdateMovieSourceReviewParams{
		ID:                       toPgUUID(sourceID),
		VerificationStatus:       status,
		PlaybackMode:             playbackMode,
		Verified:                 verified,
		EmbeddingAllowed:         embedAllowed,
		SynchronizationSupported: syncSupported,
	})
	if err != nil {
		return nil, err
	}

	fromStatus := existing.VerificationStatus
	var notePtr *string
	if strings.TrimSpace(note) != "" {
		trimmed := strings.TrimSpace(note)
		notePtr = &trimmed
	}
	_, _ = s.queries.InsertSourceReviewEvent(ctx, sqlc.InsertSourceReviewEventParams{
		SourceID:    toPgUUID(sourceID),
		ActorUserID: toPgUUID(actorUserID),
		FromStatus:  &fromStatus,
		ToStatus:    status,
		Note:        notePtr,
	})

	return &MovieSource{
		ID:                 uuidString(updated.ID),
		MovieID:            uuidString(updated.MovieID),
		ProviderContentID:  updated.ProviderContentID,
		PlaybackMode:       updated.PlaybackMode,
		EmbedURL:           updated.EmbedUrl,
		ExternalURL:        updated.ExternalUrl,
		EmbeddingAllowed:   updated.EmbeddingAllowed,
		SyncSupported:      updated.SynchronizationSupported,
		Verified:           updated.Verified,
		VerificationStatus: updated.VerificationStatus,
		SourceTitle:        updated.SourceTitle,
		ChannelID:          updated.ChannelID,
		ProviderCode:       existing.ProviderCode,
		ProviderName:       existing.ProviderName,
	}, nil
}

func (s *Service) matchMovieForVideo(ctx context.Context, videoTitle string) (pgtype.UUID, bool) {
	query := youtube.NormalizeTitleForMatch(videoTitle)
	if query == "" {
		return pgtype.UUID{}, false
	}
	rows, err := s.queries.FindMoviesByTitle(ctx, query)
	if err != nil || len(rows) == 0 {
		return pgtype.UUID{}, false
	}
	// Prefer exact-ish contains match on normalized titles.
	lowerQuery := strings.ToLower(query)
	for _, row := range rows {
		title := strings.ToLower(row.Title)
		if strings.Contains(title, lowerQuery) || strings.Contains(lowerQuery, title) {
			return row.ID, true
		}
		if row.OriginalTitle != nil {
			original := strings.ToLower(*row.OriginalTitle)
			if strings.Contains(original, lowerQuery) || strings.Contains(lowerQuery, original) {
				return row.ID, true
			}
		}
	}
	if len(rows) == 1 {
		return rows[0].ID, true
	}
	return pgtype.UUID{}, false
}

func (s *Service) upsertPendingYouTubeSource(ctx context.Context, providerID, movieID pgtype.UUID, video youtube.Video) error {
	embed := video.EmbedURL
	watch := video.WatchURL
	title := video.Title
	channelID := video.ChannelID
	_, err := s.queries.UpsertMovieSource(ctx, sqlc.UpsertMovieSourceParams{
		MovieID:                  movieID,
		ProviderID:               providerID,
		ProviderContentID:        video.ID,
		PlaybackMode:             "IN_APP",
		EmbedUrl:                 &embed,
		ExternalUrl:              &watch,
		EmbeddingAllowed:         true,
		SynchronizationSupported: true,
		Verified:                 false,
		VerificationStatus:       "PENDING_REVIEW",
		SourceTitle:              &title,
		ChannelID:                optionalNonEmpty(channelID),
		LastVerifiedAt:           pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	})
	return err
}

func mapYouTubeChannel(row sqlc.YoutubeChannel) YouTubeChannelDTO {
	var last *string
	if row.LastIngestedAt.Valid {
		formatted := row.LastIngestedAt.Time.UTC().Format(time.RFC3339)
		last = &formatted
	}
	return YouTubeChannelDTO{
		ID:                uuidString(row.ID),
		YouTubeChannelID:  row.YoutubeChannelID,
		Title:             row.Title,
		UploadsPlaylistID: row.UploadsPlaylistID,
		IsApproved:        row.IsApproved,
		LastIngestedAt:    last,
	}
}
