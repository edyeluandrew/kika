package httpapi

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kika-app/kika/services/api/internal/auth"
	"github.com/kika-app/kika/services/api/internal/catalogue"
	"github.com/kika-app/kika/services/api/internal/config"
	"github.com/kika-app/kika/services/api/internal/middleware"
	"github.com/kika-app/kika/services/api/internal/rooms"
)

// NewRouter wires middleware and application routes.
func NewRouter(cfg *config.Config, logger *slog.Logger, pool *pgxpool.Pool) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(
		middleware.RequestID(),
		middleware.Recovery(logger),
		middleware.RequestLogger(logger),
		middleware.CORS(cfg.CORSAllowedOrigins),
	)

	healthHandler := NewHealthHandler(pool, cfg.DBHealthTimeout)
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	authService := auth.NewService(pool, tokenManager, cfg.AdminEmails)
	authHandler := auth.NewHandler(authService, auth.CookieSettings{
		Secure: cfg.CookieSecure,
		Domain: cfg.CookieDomain,
	})
	catalogueService := catalogue.NewService(pool, cfg.TMDBAPIKey, cfg.YouTubeAPIKey, cfg.WatchmodeAPIKey)
	catalogueHandler := catalogue.NewHandler(catalogueService)
	roomsService := rooms.NewService(pool)
	roomsHandler := rooms.NewHandler(roomsService, tokenManager)

	go func() {
		seedCtx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
		defer cancel()
		if result, err := catalogueService.BulkPopulateCatalogue(seedCtx); err != nil {
			logger.Warn("catalogue_bulk_populate_failed", "error", err.Error())
		} else {
			logger.Info("catalogue_bulk_populate_ready", "message", result.Message)
		}
		if cfg.WatchmodeAPIKey != "" {
			if result, err := catalogueService.SyncWatchmodeAvailability(seedCtx, "US", 40); err != nil {
				logger.Warn("watchmode_sync_failed", "error", err.Error())
			} else {
				logger.Info("watchmode_sync_ready", "message", result.Message)
			}
		}
	}()

	router.GET("/health", healthHandler.Health)
	router.GET("/ready", healthHandler.Ready)
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "kika-api",
			"message": "Different places. One movie. Together.",
			"time":    time.Now().UTC(),
		})
	})

	authGroup := router.Group("/api/v1/auth")
	authGroup.Use(middleware.RateLimit(cfg.AuthRateLimitPerMinute))
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.Refresh)
		authGroup.POST("/logout", authHandler.Logout)
		authGroup.GET("/me", middleware.RequireAuth(tokenManager), authHandler.Me)
	}

	movies := router.Group("/api/v1/movies")
	{
		movies.GET("", catalogueHandler.ListMovies)
		movies.GET("/trending", catalogueHandler.Trending)
		movies.GET("/search", catalogueHandler.Search)
		movies.GET("/:id", catalogueHandler.GetMovie)
		movies.GET("/:id/sources", catalogueHandler.ListSources)
	}

	router.GET("/api/v1/genres", catalogueHandler.ListGenres)

	roomsGroup := router.Group("/api/v1/rooms")
	roomsGroup.Use(middleware.RequireAuth(tokenManager))
	{
		roomsGroup.POST("", roomsHandler.Create)
		roomsGroup.GET("/:code", roomsHandler.Get)
		roomsGroup.POST("/:code/join", roomsHandler.Join)
		roomsGroup.POST("/:code/leave", roomsHandler.Leave)
		roomsGroup.POST("/:code/close", roomsHandler.Close)
		roomsGroup.POST("/:code/playback", roomsHandler.Playback)
		roomsGroup.POST("/:code/sync-ticket", roomsHandler.SyncTicket)
	}

	router.GET("/ws/rooms/:code", roomsHandler.ServeWS)

	admin := router.Group("/api/v1/admin")
	admin.Use(middleware.RequireAuth(tokenManager), middleware.RequireAdmin(authService))
	{
		admin.POST("/catalogue/sync", catalogueHandler.SyncTMDB)
		admin.POST("/catalogue/watchmode-sync", catalogueHandler.SyncWatchmode)
		admin.POST("/catalogue/tmdb-providers-sync", catalogueHandler.SyncTMDBProviders)
		admin.GET("/youtube/channels", catalogueHandler.ListYouTubeChannels)
		admin.POST("/youtube/channels", catalogueHandler.AddYouTubeChannel)
		admin.POST("/youtube/channels/:id/ingest", catalogueHandler.IngestYouTubeChannel)
		admin.POST("/sources/attach", catalogueHandler.AttachYouTubeSource)
		admin.GET("/sources/pending", catalogueHandler.ListPendingSources)
		admin.POST("/sources/:id/publish", catalogueHandler.PublishSource)
		admin.POST("/sources/:id/reject", catalogueHandler.RejectSource)
	}

	return router
}
