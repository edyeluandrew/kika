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
	authService := auth.NewService(pool, tokenManager)
	authHandler := auth.NewHandler(authService, auth.CookieSettings{
		Secure: cfg.CookieSecure,
		Domain: cfg.CookieDomain,
	})
	catalogueService := catalogue.NewService(pool, cfg.TMDBAPIKey)
	catalogueHandler := catalogue.NewHandler(catalogueService)

	go func() {
		seedCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := catalogueService.EnsureSeeded(seedCtx); err != nil {
			logger.Warn("catalogue_auto_seed_failed", "error", err.Error())
			return
		}
		logger.Info("catalogue_auto_seed_ready")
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
	router.POST(
		"/api/v1/admin/catalogue/sync",
		middleware.RequireAuth(tokenManager),
		catalogueHandler.SyncTMDB,
	)

	return router
}
