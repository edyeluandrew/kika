package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kika-app/kika/services/api/internal/platform"
)

type Handler struct {
	service *Service
	cookies CookieSettings
}

func NewHandler(service *Service, cookies CookieSettings) *Handler {
	return &Handler{service: service, cookies: cookies}
}

type registerRequest struct {
	Email       string  `json:"email" binding:"required,email"`
	Password    string  `json:"password" binding:"required"`
	DisplayName string  `json:"displayName" binding:"required,min=2,max=80"`
	CountryCode *string `json:"countryCode"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid registration payload.", nil)
		return
	}

	if req.CountryCode != nil {
		code := strings.ToUpper(strings.TrimSpace(*req.CountryCode))
		if code != "" && len(code) != 2 {
			platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Country code must be 2 letters.", nil)
			return
		}
		req.CountryCode = &code
	}

	result, err := h.service.Register(c.Request.Context(), RegisterInput{
		Email:       req.Email,
		Password:    req.Password,
		DisplayName: req.DisplayName,
		CountryCode: req.CountryCode,
	}, sessionMeta(c))
	if err != nil {
		h.writeAuthError(c, err)
		return
	}

	SetAuthCookies(c, result, h.cookies)
	platform.Success(c, http.StatusCreated, gin.H{"user": result.User})
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid login payload.", nil)
		return
	}

	result, err := h.service.Login(c.Request.Context(), req.Email, req.Password, sessionMeta(c))
	if err != nil {
		h.writeAuthError(c, err)
		return
	}

	SetAuthCookies(c, result, h.cookies)
	platform.Success(c, http.StatusOK, gin.H{"user": result.User})
}

func (h *Handler) Refresh(c *gin.Context) {
	raw := RefreshTokenFromRequest(c)
	result, err := h.service.Refresh(c.Request.Context(), raw, sessionMeta(c))
	if err != nil {
		ClearAuthCookies(c, h.cookies)
		h.writeAuthError(c, err)
		return
	}

	SetAuthCookies(c, result, h.cookies)
	platform.Success(c, http.StatusOK, gin.H{"user": result.User})
}

func (h *Handler) Logout(c *gin.Context) {
	_ = h.service.Logout(c.Request.Context(), RefreshTokenFromRequest(c))
	ClearAuthCookies(c, h.cookies)
	platform.Success(c, http.StatusOK, gin.H{"loggedOut": true})
}

func (h *Handler) Me(c *gin.Context) {
	userIDValue, ok := c.Get(ContextUserIDKey)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}

	userID, ok := userIDValue.(uuid.UUID)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}

	user, err := h.service.Me(c.Request.Context(), userID)
	if err != nil {
		h.writeAuthError(c, err)
		return
	}

	platform.Success(c, http.StatusOK, gin.H{"user": user})
}

func (h *Handler) writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrEmailTaken):
		platform.Fail(c, http.StatusConflict, "EMAIL_TAKEN", "An account with this email already exists.", nil)
	case errors.Is(err, ErrInvalidCredentials):
		platform.Fail(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email or password is incorrect.", nil)
	case errors.Is(err, ErrUserInactive):
		platform.Fail(c, http.StatusForbidden, "USER_INACTIVE", "This account is inactive.", nil)
	case errors.Is(err, ErrInvalidRefresh):
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Session expired. Please sign in again.", nil)
	case strings.Contains(err.Error(), "password"):
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	case strings.Contains(err.Error(), "required"):
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	default:
		platform.InternalError(c)
	}
}

func sessionMeta(c *gin.Context) SessionMeta {
	return SessionMeta{
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.ClientIP(),
	}
}
