package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
	"link-shortener/internal/config"
	analyticsHttp "link-shortener/internal/features/analytics/delivery/http"
	analyticsPg "link-shortener/internal/features/analytics/infrastructure/repository"
	analyticsWorker "link-shortener/internal/features/analytics/infrastructure/worker"
	analyticsUC "link-shortener/internal/features/analytics/usecase"
	apiKeyHttp "link-shortener/internal/features/apikeys/delivery/http"
	apiKeyPg "link-shortener/internal/features/apikeys/repository/postgres"
	apiKeyUC "link-shortener/internal/features/apikeys/usecase"
	authHttp "link-shortener/internal/features/auth/delivery/http"
	authPg "link-shortener/internal/features/auth/repository/postgres"
	authUC "link-shortener/internal/features/auth/usecase"
	healthHttp "link-shortener/internal/features/health/delivery/http"
	"link-shortener/internal/features/health/usecase"
	redirectHttp "link-shortener/internal/features/redirects/delivery/http"
	redirectDomain "link-shortener/internal/features/redirects/domain"
	redirectCache "link-shortener/internal/features/redirects/infrastructure/cache"
	redirectPub "link-shortener/internal/features/redirects/infrastructure/publisher"
	redirectPg "link-shortener/internal/features/redirects/infrastructure/repository"
	redirectUC "link-shortener/internal/features/redirects/usecase"
	urlHttp "link-shortener/internal/features/urls/delivery/http"
	urlPg "link-shortener/internal/features/urls/repository/postgres"
	urlRedis "link-shortener/internal/features/urls/repository/redis"
	urlSvc "link-shortener/internal/features/urls/service"
	urlUC "link-shortener/internal/features/urls/usecase"
	userHttp "link-shortener/internal/features/users/delivery/http"
	userPg "link-shortener/internal/features/users/repository/postgres"
	userUC "link-shortener/internal/features/users/usecase"
	sharedAuth "link-shortener/internal/shared/auth"
	"link-shortener/internal/shared/infrastructure/database"
	"link-shortener/internal/shared/infrastructure/logger"
	"link-shortener/internal/shared/infrastructure/redis"
	"link-shortener/internal/shared/middleware"
)

// Server encapsulates the HTTP server, router, and core dependencies.
type Server struct {
	cfg            *config.Config
	log            *logger.Logger
	postgres       *database.Postgres
	redis          *redis.RedisClient
	httpServer     *http.Server
	engine         *gin.Engine
	clickPublisher redirectDomain.ClickEventPublisher
	clickWorker    *analyticsWorker.ClickWorker
}

// Dependencies contains the external services required by the server.
type Dependencies struct {
	Config   *config.Config
	Logger   *logger.Logger
	Postgres *database.Postgres
	Redis    *redis.RedisClient
}

// New creates and configures a new Server instance.
func New(deps Dependencies) *Server {
	if deps.Config.App.Environment == config.EnvProduction {
		gin.SetMode(gin.ReleaseMode)
	} else if deps.Config.App.Environment == config.EnvTest {
		gin.SetMode(gin.TestMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	engine := gin.New()

	// Global Middleware Pipeline
	engine.Use(middleware.RequestID(deps.Logger))
	engine.Use(middleware.Recovery(deps.Logger))
	engine.Use(middleware.HTTPLogger(deps.Logger))
	engine.Use(middleware.CORS(deps.Config.CORS))
	engine.Use(middleware.SecurityHeaders())
	engine.Use(middleware.BodyLimit(deps.Config.HTTP.MaxBodyBytes))

	// 1. Repositories & Caches
	userRepo := userPg.NewUserRepository(deps.Postgres.Pool())
	authRepo := authPg.NewAuthRepository(deps.Postgres.Pool())
	urlRepo := urlPg.NewURLRepository(deps.Postgres.Pool())
	urlCache := urlRedis.NewURLCache(deps.Redis)
	apiKeyRepo := apiKeyPg.NewPostgresAPIKeyRepo(deps.Postgres.Pool())
	base62Gen := urlSvc.NewBase62Generator()

	redirectRepo := redirectPg.NewPostgresRedirectRepo(deps.Postgres.Pool())
	redRedirectCache := redirectCache.NewRedisRedirectCache(deps.Redis)
	clickPublisher := redirectPub.NewAsyncChannelPublisher(10000, deps.Logger)

	analyticsRepo := analyticsPg.NewPostgresAnalyticsRepo(deps.Postgres.Pool())
	clickWorker := analyticsWorker.NewClickWorker(analyticsRepo, 100, 1*time.Second, deps.Logger)
	clickPublisher.SetHandler(func(e redirectDomain.ClickEvent) {
		clickWorker.Enqueue(e)
	})

	// 2. Shared Services & Use Cases
	jwtService := sharedAuth.NewJWTService(deps.Config.JWT)
	apiKeyUseCase := apiKeyUC.NewAPIKeyUseCase(apiKeyRepo)
	authMiddleware := middleware.Auth(jwtService, apiKeyUseCase)

	userUseCase := userUC.NewUserUseCase(userRepo)
	authUseCase := authUC.NewAuthUseCase(userRepo, authRepo, jwtService, deps.Config.JWT)
	urlUseCase := urlUC.NewURLUseCase(urlRepo, urlCache, base62Gen, deps.Config.App)
	healthUseCase := usecase.NewHealthUseCase(deps.Postgres, deps.Redis)
	redirectUseCase := redirectUC.NewRedirectUseCase(redirectRepo, redRedirectCache, clickPublisher, deps.Logger)
	analyticsUseCase := analyticsUC.NewAnalyticsUseCase(analyticsRepo, urlRepo)

	// 3. Delivery Handlers
	healthHandler := healthHttp.NewHandler(deps.Config.App, healthUseCase)
	authHandler := authHttp.NewHandler(authUseCase)
	userHandler := userHttp.NewHandler(userUseCase)
	urlHandler := urlHttp.NewHandler(urlUseCase)
	redirectHandler := redirectHttp.NewHandler(redirectUseCase)
	analyticsHandler := analyticsHttp.NewHandler(analyticsUseCase)
	apiKeyHandler := apiKeyHttp.NewHandler(apiKeyUseCase)

	// 4. Rate Limiting Middlewares (Redis-backed sliding window)
	var rdbClient *goredis.Client
	if deps.Redis != nil {
		rdbClient = deps.Redis.Underlying()
	}
	authRateLimiter := middleware.RateLimit(rdbClient, "auth", 10, 1*time.Minute, middleware.KeyByIP, deps.Logger)
	urlRateLimiter := middleware.RateLimit(rdbClient, "urls", 60, 1*time.Minute, middleware.KeyByClient, deps.Logger)
	analyticsRateLimiter := middleware.RateLimit(rdbClient, "analytics", 120, 1*time.Minute, middleware.KeyByClient, deps.Logger)
	apiKeysRateLimiter := middleware.RateLimit(rdbClient, "apikeys", 30, 1*time.Minute, middleware.KeyByClient, deps.Logger)
	redirectRateLimiter := middleware.RateLimit(rdbClient, "redirect", 1000, 1*time.Minute, middleware.KeyByIP, deps.Logger)

	// Mount System Routes
	healthHttp.RegisterRoutes(engine, healthHandler)

	// Mount Base API V1 Group
	apiV1 := engine.Group("/api/v1")
	{
		apiV1.GET("/ping", func(c *gin.Context) {
			middleware.JSONSuccess(c, gin.H{
				"message": "pong",
				"time":    time.Now().UTC().Format(time.RFC3339),
			})
		})

		// Auth endpoints with brute-force rate limiting
		authGroup := apiV1.Group("/auth")
		authGroup.Use(authRateLimiter)
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/refresh", authHandler.Refresh)
			authGroup.POST("/logout", authHandler.Logout)
		}

		// User profile endpoints
		userHttp.RegisterRoutes(apiV1, authMiddleware, userHandler)

		// URL Management endpoints with rate limiting
		urlsGroup := apiV1.Group("/urls")
		urlsGroup.Use(authMiddleware, urlRateLimiter)
		{
			urlsGroup.POST("", urlHandler.CreateURL)
			urlsGroup.GET("", urlHandler.ListURLs)
			urlsGroup.GET("/:id", urlHandler.GetURL)
			urlsGroup.PATCH("/:id", urlHandler.UpdateURL)
			urlsGroup.DELETE("/:id", urlHandler.DeleteURL)
		}

		// Analytics endpoints with rate limiting
		analyticsGroup := apiV1.Group("/urls")
		analyticsGroup.Use(authMiddleware, analyticsRateLimiter)
		{
			analyticsGroup.GET("/:id/analytics", analyticsHandler.GetClicks)
			analyticsGroup.GET("/:id/analytics/summary", analyticsHandler.GetSummary)
		}

		// API Key management endpoints with rate limiting
		apiKeysGroup := apiV1.Group("/api-keys")
		apiKeysGroup.Use(authMiddleware, apiKeysRateLimiter)
		{
			apiKeysGroup.POST("", apiKeyHandler.Create)
			apiKeysGroup.GET("", apiKeyHandler.List)
			apiKeysGroup.DELETE("/:id", apiKeyHandler.Revoke)
		}
	}

	// Mount Hot-Path Redirect Route (GET /:short_code) with abuse rate limiter
	engine.GET("/:short_code", redirectRateLimiter, redirectHandler.Redirect)

	addr := fmt.Sprintf("%s:%d", deps.Config.HTTP.Host, deps.Config.HTTP.Port)

	httpServer := &http.Server{
		Addr:         addr,
		Handler:      engine,
		ReadTimeout:  deps.Config.HTTP.ReadTimeout,
		WriteTimeout: deps.Config.HTTP.WriteTimeout,
		IdleTimeout:  deps.Config.HTTP.IdleTimeout,
	}

	return &Server{
		cfg:            deps.Config,
		log:            deps.Logger,
		postgres:       deps.Postgres,
		redis:          deps.Redis,
		httpServer:     httpServer,
		engine:         engine,
		clickPublisher: clickPublisher,
		clickWorker:    clickWorker,
	}
}

// Engine returns the underlying Gin engine for testing.
func (s *Server) Engine() *gin.Engine {
	return s.engine
}

// Start begins listening and serving HTTP requests.
func (s *Server) Start() error {
	s.log.Info("Starting HTTP server", map[string]interface{}{
		"addr": s.httpServer.Addr,
		"env":  s.cfg.App.Environment,
	})

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("http server failed: %w", err)
	}

	return nil
}

// Shutdown gracefully stops the HTTP server and drains analytics workers.
func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("Shutting down HTTP server gracefully")

	// 1. Stop receiving new HTTP requests and wait for in-flight requests to complete
	err := s.httpServer.Shutdown(ctx)

	// 2. Drain publisher in-flight analytics events
	if s.clickPublisher != nil {
		_ = s.clickPublisher.Close()
	}

	// 3. Flush buffered click event batches to database
	if s.clickWorker != nil {
		_ = s.clickWorker.Close()
	}

	return err
}
