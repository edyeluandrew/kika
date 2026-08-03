package rooms

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kika-app/kika/services/api/internal/database/sqlc"
)

var (
	ErrMovieNotFound   = errors.New("movie not found")
	ErrRoomNotFound    = errors.New("room not found")
	ErrRoomClosed      = errors.New("room closed")
	ErrRoomFull        = errors.New("room full")
	ErrNotMember       = errors.New("not a room member")
	ErrHostRequired    = errors.New("host required")
	ErrAlreadyMember   = errors.New("already a room member")
	ErrInvalidPlayback = errors.New("invalid playback action")
)

type Service struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
	hub     *Hub
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		pool:    pool,
		queries: sqlc.New(pool),
		hub:     NewHub(),
	}
}

func (s *Service) Hub() *Hub { return s.hub }

type MovieSummary struct {
	ID          string  `json:"id"`
	Slug        string  `json:"slug"`
	Title       string  `json:"title"`
	Overview    *string `json:"overview,omitempty"`
	ReleaseYear *int32  `json:"releaseYear,omitempty"`
	PosterURL   *string `json:"posterUrl,omitempty"`
	BackdropURL *string `json:"backdropUrl,omitempty"`
}

type SourceSummary struct {
	ID           string  `json:"id"`
	ProviderCode string  `json:"providerCode"`
	ProviderName string  `json:"providerName"`
	PlaybackMode string  `json:"playbackMode"`
	EmbedURL     *string `json:"embedUrl,omitempty"`
	SourceTitle  *string `json:"sourceTitle,omitempty"`
}

type Member struct {
	UserID      string    `json:"userId"`
	DisplayName string    `json:"displayName"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joinedAt"`
}

type RoomView struct {
	ID          string         `json:"id"`
	Code        string         `json:"code"`
	Status      string         `json:"status"`
	HostUserID  string         `json:"hostUserId"`
	MaxMembers  int32          `json:"maxMembers"`
	MemberCount int            `json:"memberCount"`
	Movie       MovieSummary   `json:"movie"`
	Source      *SourceSummary `json:"source,omitempty"`
	Members     []Member       `json:"members"`
	Playback    PlaybackState  `json:"playback"`
	CreatedAt   time.Time      `json:"createdAt"`
	ClosedAt    *time.Time     `json:"closedAt,omitempty"`
	You         YouState       `json:"you"`
}

type YouState struct {
	UserID   string `json:"userId"`
	Role     string `json:"role,omitempty"`
	IsMember bool   `json:"isMember"`
	IsHost   bool   `json:"isHost"`
}

func (s *Service) Create(ctx context.Context, hostUserID uuid.UUID, movieID uuid.UUID) (*RoomView, error) {
	movie, err := s.queries.GetPublishedMovieForRoom(ctx, toPgUUID(movieID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMovieNotFound
		}
		return nil, err
	}

	var sourceID pgtype.UUID
	if source, srcErr := s.queries.GetPreferredRoomSource(ctx, movie.ID); srcErr == nil {
		sourceID = source.ID
	}

	const maxMembers int32 = 20
	var room sqlc.WatchRoom
	for attempt := 0; attempt < 8; attempt++ {
		code, codeErr := generateRoomCode()
		if codeErr != nil {
			return nil, codeErr
		}
		room, err = s.queries.CreateWatchRoom(ctx, sqlc.CreateWatchRoomParams{
			Code:       code,
			MovieID:    movie.ID,
			HostUserID: toPgUUID(hostUserID),
			SourceID:   sourceID,
			MaxMembers: maxMembers,
		})
		if err == nil {
			break
		}
		if !isUniqueViolation(err) {
			return nil, err
		}
	}
	if err != nil {
		return nil, fmt.Errorf("unable to allocate room code: %w", err)
	}

	_, err = s.queries.AddWatchRoomMember(ctx, sqlc.AddWatchRoomMemberParams{
		RoomID: room.ID,
		UserID: toPgUUID(hostUserID),
		Role:   "HOST",
	})
	if err != nil {
		return nil, err
	}

	s.hub.ensure(room.Code, uuidString(room.ID))
	return s.buildView(ctx, room, hostUserID)
}

func (s *Service) GetByCode(ctx context.Context, viewerID uuid.UUID, code string) (*RoomView, error) {
	room, err := s.queries.GetWatchRoomByCode(ctx, normalizeCode(code))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	return s.buildView(ctx, room, viewerID)
}

func (s *Service) Join(ctx context.Context, userID uuid.UUID, code string) (*RoomView, error) {
	room, err := s.queries.GetWatchRoomByCode(ctx, normalizeCode(code))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	if room.Status != "OPEN" {
		return nil, ErrRoomClosed
	}

	if _, err := s.queries.GetActiveRoomMember(ctx, sqlc.GetActiveRoomMemberParams{
		RoomID: room.ID,
		UserID: toPgUUID(userID),
	}); err == nil {
		return s.buildView(ctx, room, userID)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	count, err := s.queries.CountActiveRoomMembers(ctx, room.ID)
	if err != nil {
		return nil, err
	}
	if count >= int64(room.MaxMembers) {
		return nil, ErrRoomFull
	}

	_, err = s.queries.AddWatchRoomMember(ctx, sqlc.AddWatchRoomMemberParams{
		RoomID: room.ID,
		UserID: toPgUUID(userID),
		Role:   "MEMBER",
	})
	if err != nil {
		if isUniqueViolation(err) {
			return s.buildView(ctx, room, userID)
		}
		return nil, err
	}

	if user, userErr := s.queries.GetUserByID(ctx, toPgUUID(userID)); userErr == nil {
		s.hub.BroadcastParticipant(room.Code, uuidString(room.ID), "participant.joined", userID, user.DisplayName)
	}

	return s.buildView(ctx, room, userID)
}

func (s *Service) Leave(ctx context.Context, userID uuid.UUID, code string) (*RoomView, error) {
	room, err := s.queries.GetWatchRoomByCode(ctx, normalizeCode(code))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}

	member, err := s.queries.GetActiveRoomMember(ctx, sqlc.GetActiveRoomMemberParams{
		RoomID: room.ID,
		UserID: toPgUUID(userID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotMember
		}
		return nil, err
	}

	if _, err := s.queries.LeaveWatchRoom(ctx, sqlc.LeaveWatchRoomParams{
		RoomID: room.ID,
		UserID: toPgUUID(userID),
	}); err != nil {
		return nil, err
	}

	displayName := "Member"
	if user, userErr := s.queries.GetUserByID(ctx, toPgUUID(userID)); userErr == nil {
		displayName = user.DisplayName
		s.hub.BroadcastParticipant(room.Code, uuidString(room.ID), "participant.left", userID, displayName)
	}

	// If the host leaves an open room, close it so the lobby doesn't go orphan.
	if member.Role == "HOST" && room.Status == "OPEN" {
		if closed, closeErr := s.queries.CloseWatchRoom(ctx, room.ID); closeErr == nil {
			room = closed
			s.hub.BroadcastParticipant(room.Code, uuidString(room.ID), "room.closed", userID, displayName)
		}
	}

	return s.buildView(ctx, room, userID)
}

func (s *Service) Close(ctx context.Context, userID uuid.UUID, code string) (*RoomView, error) {
	room, err := s.queries.GetWatchRoomByCode(ctx, normalizeCode(code))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	if room.Status != "OPEN" {
		return s.buildView(ctx, room, userID)
	}

	hostID, err := fromPgUUID(room.HostUserID)
	if err != nil || hostID != userID {
		return nil, ErrHostRequired
	}

	closed, err := s.queries.CloseWatchRoom(ctx, room.ID)
	if err != nil {
		return nil, err
	}
	if user, userErr := s.queries.GetUserByID(ctx, toPgUUID(userID)); userErr == nil {
		s.hub.BroadcastParticipant(closed.Code, uuidString(closed.ID), "room.closed", userID, user.DisplayName)
	}
	return s.buildView(ctx, closed, userID)
}

type PlaybackCommand struct {
	Action     string `json:"action"`
	PositionMs int64  `json:"positionMs"`
}

func (s *Service) ControlPlayback(ctx context.Context, userID uuid.UUID, code string, cmd PlaybackCommand) (*RoomView, error) {
	room, err := s.queries.GetWatchRoomByCode(ctx, normalizeCode(code))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	if room.Status != "OPEN" {
		return nil, ErrRoomClosed
	}

	hostID, err := fromPgUUID(room.HostUserID)
	if err != nil || hostID != userID {
		return nil, ErrHostRequired
	}
	if _, err := s.queries.GetActiveRoomMember(ctx, sqlc.GetActiveRoomMemberParams{
		RoomID: room.ID,
		UserID: toPgUUID(userID),
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotMember
		}
		return nil, err
	}

	eventType := ""
	switch strings.ToLower(strings.TrimSpace(cmd.Action)) {
	case "play":
		eventType = "playback.play"
	case "pause":
		eventType = "playback.pause"
	case "seek":
		eventType = "playback.seek"
	case "sync":
		eventType = "playback.sync"
	default:
		return nil, ErrInvalidPlayback
	}

	if _, _, err := s.hub.ApplyPlayback(room.Code, uuidString(room.ID), userID, eventType, cmd.PositionMs); err != nil {
		return nil, err
	}
	return s.buildView(ctx, room, userID)
}

func (s *Service) RequireActiveMember(ctx context.Context, userID uuid.UUID, code string) (sqlc.WatchRoom, error) {
	room, err := s.queries.GetWatchRoomByCode(ctx, normalizeCode(code))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.WatchRoom{}, ErrRoomNotFound
		}
		return sqlc.WatchRoom{}, err
	}
	if room.Status != "OPEN" {
		return sqlc.WatchRoom{}, ErrRoomClosed
	}
	if _, err := s.queries.GetActiveRoomMember(ctx, sqlc.GetActiveRoomMemberParams{
		RoomID: room.ID,
		UserID: toPgUUID(userID),
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.WatchRoom{}, ErrNotMember
		}
		return sqlc.WatchRoom{}, err
	}
	return room, nil
}

func (s *Service) buildView(ctx context.Context, room sqlc.WatchRoom, viewerID uuid.UUID) (*RoomView, error) {
	movie, err := s.queries.GetPublishedMovieForRoom(ctx, room.MovieID)
	if err != nil {
		return nil, err
	}

	membersRows, err := s.queries.ListActiveRoomMembers(ctx, room.ID)
	if err != nil {
		return nil, err
	}

	members := make([]Member, 0, len(membersRows))
	you := YouState{UserID: viewerID.String()}
	for _, row := range membersRows {
		uid, uidErr := fromPgUUID(row.UserID)
		if uidErr != nil {
			continue
		}
		members = append(members, Member{
			UserID:      uid.String(),
			DisplayName: row.DisplayName,
			Role:        row.Role,
			JoinedAt:    row.JoinedAt.Time,
		})
		if uid == viewerID {
			you.IsMember = true
			you.Role = row.Role
			you.IsHost = row.Role == "HOST"
		}
	}

	hostID, _ := fromPgUUID(room.HostUserID)
	if !you.IsHost && hostID == viewerID {
		you.IsHost = true
	}

	var source *SourceSummary
	if room.SourceID.Valid {
		if preferred, srcErr := s.queries.GetPreferredRoomSource(ctx, room.MovieID); srcErr == nil {
			source = &SourceSummary{
				ID:           uuidString(preferred.ID),
				ProviderCode: preferred.ProviderCode,
				ProviderName: preferred.ProviderName,
				PlaybackMode: preferred.PlaybackMode,
				EmbedURL:     preferred.EmbedUrl,
				SourceTitle:  preferred.SourceTitle,
			}
		}
	} else if preferred, srcErr := s.queries.GetPreferredRoomSource(ctx, room.MovieID); srcErr == nil {
		source = &SourceSummary{
			ID:           uuidString(preferred.ID),
			ProviderCode: preferred.ProviderCode,
			ProviderName: preferred.ProviderName,
			PlaybackMode: preferred.PlaybackMode,
			EmbedURL:     preferred.EmbedUrl,
			SourceTitle:  preferred.SourceTitle,
		}
	}

	var closedAt *time.Time
	if room.ClosedAt.Valid {
		t := room.ClosedAt.Time
		closedAt = &t
	}

	return &RoomView{
		ID:          uuidString(room.ID),
		Code:        room.Code,
		Status:      room.Status,
		HostUserID:  hostID.String(),
		MaxMembers:  room.MaxMembers,
		MemberCount: len(members),
		Movie: MovieSummary{
			ID:          uuidString(movie.ID),
			Slug:        movie.Slug,
			Title:       movie.Title,
			Overview:    movie.Overview,
			ReleaseYear: movie.ReleaseYear,
			PosterURL:   movie.PosterUrl,
			BackdropURL: movie.BackdropUrl,
		},
		Source:    source,
		Members:   members,
		Playback:  s.hub.Snapshot(room.Code),
		CreatedAt: room.CreatedAt.Time,
		ClosedAt:  closedAt,
		You:       you,
	}, nil
}

func generateRoomCode() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	var b strings.Builder
	b.Grow(6)
	for i := 0; i < 6; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	return b.String(), nil
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func fromPgUUID(id pgtype.UUID) (uuid.UUID, error) {
	if !id.Valid {
		return uuid.Nil, errors.New("invalid uuid")
	}
	return uuid.UUID(id.Bytes), nil
}

func uuidString(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return uuid.UUID(id.Bytes).String()
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "duplicate key")
}
