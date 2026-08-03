package rooms

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kika-app/kika/services/api/internal/auth"
	"github.com/kika-app/kika/services/api/internal/platform"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type createRoomRequest struct {
	MovieID string `json:"movieId" binding:"required"`
}

func (h *Handler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}

	var req createRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "movieId is required.", nil)
		return
	}
	movieID, err := uuid.Parse(strings.TrimSpace(req.MovieID))
	if err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid movie id.", nil)
		return
	}

	room, err := h.service.Create(c.Request.Context(), userID, movieID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	platform.Success(c, http.StatusCreated, gin.H{"room": room})
}

func (h *Handler) Get(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}

	room, err := h.service.GetByCode(c.Request.Context(), userID, c.Param("code"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"room": room})
}

func (h *Handler) Join(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}

	room, err := h.service.Join(c.Request.Context(), userID, c.Param("code"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"room": room})
}

func (h *Handler) Leave(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}

	room, err := h.service.Leave(c.Request.Context(), userID, c.Param("code"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"room": room})
}

func (h *Handler) Close(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}

	room, err := h.service.Close(c.Request.Context(), userID, c.Param("code"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"room": room})
}

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	raw, ok := c.Get(auth.ContextUserIDKey)
	if !ok {
		return uuid.Nil, false
	}
	id, ok := raw.(uuid.UUID)
	return id, ok
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrMovieNotFound):
		platform.Fail(c, http.StatusNotFound, "NOT_FOUND", "Movie not found.", nil)
	case errors.Is(err, ErrRoomNotFound):
		platform.Fail(c, http.StatusNotFound, "ROOM_NOT_FOUND", "Room not found.", nil)
	case errors.Is(err, ErrRoomClosed):
		platform.Fail(c, http.StatusConflict, "ROOM_CLOSED", "This room is closed.", nil)
	case errors.Is(err, ErrRoomFull):
		platform.Fail(c, http.StatusConflict, "ROOM_FULL", "This room is full.", nil)
	case errors.Is(err, ErrNotMember):
		platform.Fail(c, http.StatusForbidden, "NOT_ROOM_MEMBER", "You are not in this room.", nil)
	case errors.Is(err, ErrHostRequired):
		platform.Fail(c, http.StatusForbidden, "HOST_REQUIRED", "Only the host can do that.", nil)
	case errors.Is(err, ErrAlreadyMember):
		platform.Fail(c, http.StatusConflict, "VALIDATION_ERROR", "Already in this room.", nil)
	default:
		platform.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Room request failed.", gin.H{
			"message": err.Error(),
		})
	}
}
