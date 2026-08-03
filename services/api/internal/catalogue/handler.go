package catalogue

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/kika-app/kika/services/api/internal/platform"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListMovies(c *gin.Context) {
	filters := ListFilters{
		Search:   c.Query("search"),
		Genre:    c.Query("genre"),
		Country:  c.Query("country"),
		Provider: c.Query("provider"),
		Sort:     c.DefaultQuery("sort", "popular"),
		Page:     queryInt(c, "page", 1),
		Limit:    queryInt(c, "limit", 20),
	}

	if raw := c.Query("playable"); raw != "" {
		value := strings.EqualFold(raw, "true") || raw == "1"
		filters.Playable = &value
	}

	result, err := h.service.ListMovies(c.Request.Context(), filters)
	if err != nil {
		platform.InternalError(c)
		return
	}

	platform.Success(c, http.StatusOK, result)
}

func (h *Handler) Trending(c *gin.Context) {
	filters := ListFilters{
		Sort:  "trending",
		Page:  queryInt(c, "page", 1),
		Limit: queryInt(c, "limit", 20),
	}
	result, err := h.service.ListMovies(c.Request.Context(), filters)
	if err != nil {
		platform.InternalError(c)
		return
	}
	platform.Success(c, http.StatusOK, result)
}

func (h *Handler) Search(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		query = strings.TrimSpace(c.Query("search"))
	}
	if query == "" {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Search query is required.", nil)
		return
	}

	filters := ListFilters{
		Search: query,
		Genre:  c.Query("genre"),
		Sort:   "popular",
		Page:   queryInt(c, "page", 1),
		Limit:  queryInt(c, "limit", 20),
	}
	result, err := h.service.ListMovies(c.Request.Context(), filters)
	if err != nil {
		platform.InternalError(c)
		return
	}
	platform.Success(c, http.StatusOK, result)
}

func (h *Handler) GetMovie(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid movie id.", nil)
		return
	}

	movie, err := h.service.GetMovie(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			platform.Fail(c, http.StatusNotFound, "NOT_FOUND", "Movie not found.", nil)
			return
		}
		platform.InternalError(c)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"movie": movie})
}

func (h *Handler) ListSources(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid movie id.", nil)
		return
	}

	movie, err := h.service.GetMovie(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			platform.Fail(c, http.StatusNotFound, "NOT_FOUND", "Movie not found.", nil)
			return
		}
		platform.InternalError(c)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"sources": movie.Sources})
}

func (h *Handler) ListGenres(c *gin.Context) {
	genres, err := h.service.ListGenres(c.Request.Context())
	if err != nil {
		platform.InternalError(c)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"genres": genres})
}

func (h *Handler) SyncTMDB(c *gin.Context) {
	result, err := h.service.SyncTMDB(c.Request.Context())
	if err != nil {
		platform.Fail(c, http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "TMDB sync failed.", gin.H{
			"message": err.Error(),
		})
		return
	}
	platform.Success(c, http.StatusOK, result)
}

func queryInt(c *gin.Context, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
