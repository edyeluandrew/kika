package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kika-app/kika/services/api/internal/database/sqlc"
)

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user inactive")
	ErrInvalidRefresh     = errors.New("invalid refresh token")
)

type Service struct {
	pool        *pgxpool.Pool
	queries     *sqlc.Queries
	tokens      *TokenManager
	adminEmails map[string]struct{}
}

func NewService(pool *pgxpool.Pool, tokens *TokenManager, adminEmails []string) *Service {
	admins := make(map[string]struct{}, len(adminEmails))
	for _, email := range adminEmails {
		normalized := strings.ToLower(strings.TrimSpace(email))
		if normalized != "" {
			admins[normalized] = struct{}{}
		}
	}
	return &Service{
		pool:        pool,
		queries:     sqlc.New(pool),
		tokens:      tokens,
		adminEmails: admins,
	}
}

type UserDTO struct {
	ID          string  `json:"id"`
	Email       string  `json:"email"`
	DisplayName string  `json:"displayName"`
	Role        string  `json:"role"`
	CountryCode *string `json:"countryCode"`
	CreatedAt   string  `json:"createdAt"`
}

type SessionMeta struct {
	UserAgent string
	IPAddress string
}

type AuthResult struct {
	User           UserDTO
	AccessToken    string
	RefreshToken   string
	AccessTTL      time.Duration
	RefreshTTL     time.Duration
	RefreshTokenID pgtype.UUID
}

type RegisterInput struct {
	Email       string
	Password    string
	DisplayName string
	CountryCode *string
}

func (s *Service) Register(ctx context.Context, input RegisterInput, meta SessionMeta) (*AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	displayName := strings.TrimSpace(input.DisplayName)

	if email == "" || displayName == "" {
		return nil, fmt.Errorf("email and display name are required")
	}
	if err := ValidatePasswordStrength(input.Password); err != nil {
		return nil, err
	}

	hash, err := HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	q := s.queries.WithTx(tx)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
		DisplayName:  displayName,
		Role:         s.roleForEmail(email),
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	var country *string
	if input.CountryCode != nil {
		code := strings.ToUpper(strings.TrimSpace(*input.CountryCode))
		if code != "" {
			country = &code
		}
	}

	profile, err := q.CreateProfile(ctx, sqlc.CreateProfileParams{
		UserID:            user.ID,
		CountryCode:       country,
		PreferredLanguage: "en",
	})
	if err != nil {
		return nil, err
	}

	result, err := s.createSession(ctx, q, userRecordFromCreate(user), profile.CountryCode, meta)
	if err != nil {
		return nil, err
	}

	if err := s.recordAuthEvent(ctx, q, user.ID, "REGISTER", &email, meta, map[string]any{
		"displayName": displayName,
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *Service) Login(ctx context.Context, email, password string, meta SessionMeta) (*AuthResult, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))

	user, err := s.queries.GetUserByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			_ = s.recordAuthEvent(ctx, s.queries, pgtype.UUID{}, "LOGIN_FAILED", &normalizedEmail, meta, map[string]any{
				"reason": "unknown_email",
			})
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, ErrUserInactive
	}
	if !CheckPassword(user.PasswordHash, password) {
		_ = s.recordAuthEvent(ctx, s.queries, user.ID, "LOGIN_FAILED", &normalizedEmail, meta, map[string]any{
			"reason": "bad_password",
		})
		return nil, ErrInvalidCredentials
	}

	var country *string
	profile, err := s.queries.GetProfileByUserID(ctx, user.ID)
	if err == nil {
		country = profile.CountryCode
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	q := s.queries.WithTx(tx)
	record := userRecordFromEmail(user)
	record, err = s.ensureAdminRole(ctx, q, record)
	if err != nil {
		return nil, err
	}
	result, err := s.createSession(ctx, q, record, country, meta)
	if err != nil {
		return nil, err
	}

	if err := s.recordAuthEvent(ctx, q, user.ID, "LOGIN", &normalizedEmail, meta, nil); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *Service) Refresh(ctx context.Context, rawRefresh string, meta SessionMeta) (*AuthResult, error) {
	if strings.TrimSpace(rawRefresh) == "" {
		_ = s.recordAuthEvent(ctx, s.queries, pgtype.UUID{}, "REFRESH_FAILED", nil, meta, map[string]any{
			"reason": "missing_token",
		})
		return nil, ErrInvalidRefresh
	}

	stored, err := s.queries.GetRefreshTokenByHash(ctx, HashRefreshToken(rawRefresh))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			_ = s.recordAuthEvent(ctx, s.queries, pgtype.UUID{}, "REFRESH_FAILED", nil, meta, map[string]any{
				"reason": "unknown_token",
			})
			return nil, ErrInvalidRefresh
		}
		return nil, err
	}

	if stored.RevokedAt.Valid || !stored.ExpiresAt.Valid || time.Now().UTC().After(stored.ExpiresAt.Time) {
		_ = s.recordAuthEvent(ctx, s.queries, stored.UserID, "REFRESH_FAILED", nil, meta, map[string]any{
			"reason": "expired_or_revoked",
		})
		return nil, ErrInvalidRefresh
	}

	user, err := s.queries.GetUserByID(ctx, stored.UserID)
	if err != nil {
		return nil, ErrInvalidRefresh
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}

	var country *string
	profile, err := s.queries.GetProfileByUserID(ctx, user.ID)
	if err == nil {
		country = profile.CountryCode
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	q := s.queries.WithTx(tx)
	record := userRecordFromID(user)
	record, err = s.ensureAdminRole(ctx, q, record)
	if err != nil {
		return nil, err
	}
	result, err := s.createSession(ctx, q, record, country, meta)
	if err != nil {
		return nil, err
	}

	if err := q.RevokeRefreshToken(ctx, sqlc.RevokeRefreshTokenParams{
		ID:         stored.ID,
		ReplacedBy: result.RefreshTokenID,
	}); err != nil {
		return nil, err
	}
	if err := q.RevokeUserSessionByRefreshToken(ctx, stored.ID); err != nil {
		return nil, err
	}

	email := user.Email
	if err := s.recordAuthEvent(ctx, q, user.ID, "REFRESH", &email, meta, nil); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *Service) Logout(ctx context.Context, rawRefresh string) error {
	if strings.TrimSpace(rawRefresh) == "" {
		return nil
	}

	stored, err := s.queries.GetRefreshTokenByHash(ctx, HashRefreshToken(rawRefresh))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	q := s.queries.WithTx(tx)
	if err := q.RevokeRefreshToken(ctx, sqlc.RevokeRefreshTokenParams{
		ID:         stored.ID,
		ReplacedBy: pgtype.UUID{},
	}); err != nil {
		return err
	}
	if err := q.RevokeUserSessionByRefreshToken(ctx, stored.ID); err != nil {
		return err
	}

	var email *string
	if user, err := q.GetUserByID(ctx, stored.UserID); err == nil {
		email = &user.Email
	}

	if err := s.recordAuthEvent(ctx, q, stored.UserID, "LOGOUT", email, SessionMeta{}, nil); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (*UserDTO, error) {
	user, err := s.queries.GetUserByID(ctx, toPgUUID(userID))
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}

	var country *string
	profile, err := s.queries.GetProfileByUserID(ctx, user.ID)
	if err == nil {
		country = profile.CountryCode
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	_ = s.queries.TouchUserSessionsByUser(ctx, user.ID)

	record := userRecordFromID(user)
	record, err = s.ensureAdminRole(ctx, s.queries, record)
	if err != nil {
		return nil, err
	}

	dto := toUserDTO(record, country)
	return &dto, nil
}

func (s *Service) IsAdmin(ctx context.Context, userID uuid.UUID) (bool, error) {
	user, err := s.queries.GetUserByID(ctx, toPgUUID(userID))
	if err != nil {
		return false, err
	}
	record := userRecordFromID(user)
	record, err = s.ensureAdminRole(ctx, s.queries, record)
	if err != nil {
		return false, err
	}
	return record.Role == "ADMIN", nil
}

func (s *Service) createSession(
	ctx context.Context,
	q *sqlc.Queries,
	user userRecord,
	countryCode *string,
	meta SessionMeta,
) (*AuthResult, error) {
	userUUID, err := fromPgUUID(user.ID)
	if err != nil {
		return nil, err
	}

	accessToken, _, err := s.tokens.IssueAccessToken(userUUID, user.Email, user.DisplayName)
	if err != nil {
		return nil, err
	}

	rawRefresh, refreshHash, err := NewRefreshToken()
	if err != nil {
		return nil, err
	}

	ua := optionalString(meta.UserAgent)
	ip := optionalString(meta.IPAddress)

	refreshRow, err := q.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
		UserID:    user.ID,
		TokenHash: refreshHash,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().UTC().Add(s.tokens.RefreshTTL()), Valid: true},
		UserAgent: ua,
		IpAddress: ip,
	})
	if err != nil {
		return nil, err
	}

	_, err = q.CreateUserSession(ctx, sqlc.CreateUserSessionParams{
		UserID:         user.ID,
		RefreshTokenID: refreshRow.ID,
		UserAgent:      ua,
		IpAddress:      ip,
	})
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:           toUserDTO(user, countryCode),
		AccessToken:    accessToken,
		RefreshToken:   rawRefresh,
		AccessTTL:      s.tokens.AccessTTL(),
		RefreshTTL:     s.tokens.RefreshTTL(),
		RefreshTokenID: refreshRow.ID,
	}, nil
}

func (s *Service) recordAuthEvent(
	ctx context.Context,
	q *sqlc.Queries,
	userID pgtype.UUID,
	eventType string,
	email *string,
	meta SessionMeta,
	metadata map[string]any,
) error {
	if metadata == nil {
		metadata = map[string]any{}
	}

	raw, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	_, err = q.CreateAuthEvent(ctx, sqlc.CreateAuthEventParams{
		UserID:    userID,
		EventType: eventType,
		Email:     email,
		IpAddress: optionalString(meta.IPAddress),
		UserAgent: optionalString(meta.UserAgent),
		Metadata:  raw,
	})
	return err
}

func toUserDTO(user userRecord, countryCode *string) UserDTO {
	createdAt := ""
	if user.CreatedAt.Valid {
		createdAt = user.CreatedAt.Time.UTC().Format(time.RFC3339)
	}

	id := ""
	if user.ID.Valid {
		id = uuid.UUID(user.ID.Bytes).String()
	}

	var country *string
	if countryCode != nil {
		trimmed := strings.TrimSpace(*countryCode)
		if trimmed != "" {
			country = &trimmed
		}
	}

	role := user.Role
	if role == "" {
		role = "USER"
	}

	return UserDTO{
		ID:          id,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        role,
		CountryCode: country,
		CreatedAt:   createdAt,
	}
}

type userRecord struct {
	ID           pgtype.UUID
	Email        string
	PasswordHash string
	DisplayName  string
	Role         string
	IsActive     bool
	CreatedAt    pgtype.Timestamptz
}

func userRecordFromCreate(user sqlc.CreateUserRow) userRecord {
	return userRecord{
		ID: user.ID, Email: user.Email, PasswordHash: user.PasswordHash,
		DisplayName: user.DisplayName, Role: user.Role, IsActive: user.IsActive, CreatedAt: user.CreatedAt,
	}
}

func userRecordFromEmail(user sqlc.GetUserByEmailRow) userRecord {
	return userRecord{
		ID: user.ID, Email: user.Email, PasswordHash: user.PasswordHash,
		DisplayName: user.DisplayName, Role: user.Role, IsActive: user.IsActive, CreatedAt: user.CreatedAt,
	}
}

func userRecordFromID(user sqlc.GetUserByIDRow) userRecord {
	return userRecord{
		ID: user.ID, Email: user.Email, PasswordHash: user.PasswordHash,
		DisplayName: user.DisplayName, Role: user.Role, IsActive: user.IsActive, CreatedAt: user.CreatedAt,
	}
}

func (s *Service) roleForEmail(email string) string {
	if _, ok := s.adminEmails[strings.ToLower(strings.TrimSpace(email))]; ok {
		return "ADMIN"
	}
	return "USER"
}

func (s *Service) ensureAdminRole(ctx context.Context, q *sqlc.Queries, user userRecord) (userRecord, error) {
	desired := s.roleForEmail(user.Email)
	if desired != "ADMIN" || user.Role == "ADMIN" {
		return user, nil
	}
	updated, err := q.UpdateUserRole(ctx, sqlc.UpdateUserRoleParams{
		ID:   user.ID,
		Role: "ADMIN",
	})
	if err != nil {
		return user, err
	}
	user.Role = updated.Role
	return user, nil
}

func optionalString(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func fromPgUUID(id pgtype.UUID) (uuid.UUID, error) {
	if !id.Valid {
		return uuid.Nil, fmt.Errorf("invalid uuid")
	}
	return uuid.UUID(id.Bytes), nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
