package catalogue

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/kika-app/kika/services/api/internal/auth"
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
	result, err := h.service.BulkPopulateCatalogue(c.Request.Context())
	if err != nil {
		platform.Fail(c, http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "TMDB sync failed.", gin.H{
			"message": err.Error(),
		})
		return
	}
	platform.Success(c, http.StatusOK, result)
}

func (h *Handler) SyncWatchmode(c *gin.Context) {
	region := c.DefaultQuery("region", "US")
	result, err := h.service.SyncWatchmodeAvailability(c.Request.Context(), region, queryInt(c, "limit", 40))
	if err != nil {
		platform.Fail(c, http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "Watchmode sync failed.", gin.H{
			"message": err.Error(),
		})
		return
	}
	platform.Success(c, http.StatusOK, result)
}

func (h *Handler) SyncTMDBProviders(c *gin.Context) {
	regionsRaw := c.DefaultQuery("regions", "UG,KE,TZ,ZA,NG")
	regions := strings.Split(regionsRaw, ",")
	result, err := h.service.SyncTMDBWatchProviders(c.Request.Context(), regions, queryInt(c, "limit", 80))
	if err != nil {
		platform.Fail(c, http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "TMDB where-to-watch sync failed.", gin.H{
			"message": err.Error(),
		})
		return
	}
	platform.Success(c, http.StatusOK, result)
}

func (h *Handler) ListYouTubeChannels(c *gin.Context) {
	channels, err := h.service.ListYouTubeChannels(c.Request.Context())
	if err != nil {
		platform.InternalError(c)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"channels": channels})
}

type addChannelRequest struct {
	ChannelID string `json:"channelId" binding:"required"`
	Title     string `json:"title"`
}

func (h *Handler) AddYouTubeChannel(c *gin.Context) {
	var req addChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "channelId is required.", nil)
		return
	}
	channel, err := h.service.AddYouTubeChannel(c.Request.Context(), req.ChannelID, req.Title)
	if err != nil {
		platform.Fail(c, http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "Unable to add YouTube channel.", gin.H{
			"message": err.Error(),
		})
		return
	}
	platform.Success(c, http.StatusCreated, gin.H{"channel": channel})
}

func (h *Handler) IngestYouTubeChannel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid channel id.", nil)
		return
	}
	result, err := h.service.IngestYouTubeChannel(c.Request.Context(), id)
	if err != nil {
		platform.Fail(c, http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "YouTube ingest failed.", gin.H{
			"message": err.Error(),
		})
		return
	}
	platform.Success(c, http.StatusOK, result)
}

type attachSourceRequest struct {
	MovieID        string `json:"movieId" binding:"required"`
	YouTubeVideoID string `json:"youtubeVideoId" binding:"required"`
}

func (h *Handler) AttachYouTubeSource(c *gin.Context) {
	var req attachSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "movieId and youtubeVideoId are required.", nil)
		return
	}
	movieID, err := uuid.Parse(req.MovieID)
	if err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid movie id.", nil)
		return
	}
	source, err := h.service.AttachYouTubeSource(c.Request.Context(), movieID, req.YouTubeVideoID)
	if err != nil {
		platform.Fail(c, http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "Unable to attach YouTube source.", gin.H{
			"message": err.Error(),
		})
		return
	}
	platform.Success(c, http.StatusCreated, gin.H{"source": source})
}

func (h *Handler) ListPendingSources(c *gin.Context) {
	sources, total, err := h.service.ListPendingSources(
		c.Request.Context(),
		queryInt(c, "page", 1),
		queryInt(c, "limit", 20),
	)
	if err != nil {
		platform.InternalError(c)
		return
	}
	platform.Success(c, http.StatusOK, gin.H{
		"items": sources,
		"total": total,
	})
}

type reviewRequest struct {
	Note string `json:"note"`
}

func (h *Handler) PublishSource(c *gin.Context) {
	h.reviewSource(c, true)
}

func (h *Handler) RejectSource(c *gin.Context) {
	h.reviewSource(c, false)
}

func (h *Handler) reviewSource(c *gin.Context, publish bool) {
	sourceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid source id.", nil)
		return
	}
	userIDValue, ok := c.Get(auth.ContextUserIDKey)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}
	userID, ok := userIDValue.(uuid.UUID)
	if !ok {
		platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
		return
	}
	var req reviewRequest
	_ = c.ShouldBindJSON(&req)

	var source *MovieSource
	if publish {
		source, err = h.service.PublishSource(c.Request.Context(), sourceID, userID, req.Note)
	} else {
		source, err = h.service.RejectSource(c.Request.Context(), sourceID, userID, req.Note)
	}
	if err != nil {
		platform.Fail(c, http.StatusBadRequest, "SOURCE_PENDING_REVIEW", "Unable to update source review.", gin.H{
			"message": err.Error(),
		})
		return
	}
	platform.Success(c, http.StatusOK, gin.H{"source": source})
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
