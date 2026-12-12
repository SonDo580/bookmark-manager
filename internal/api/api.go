package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/SonDo580/bookmark-manager/docs"
	"github.com/SonDo580/bookmark-manager/internal/api/middleware"
	"github.com/SonDo580/bookmark-manager/internal/config"
	"github.com/SonDo580/bookmark-manager/internal/handler"
	"github.com/SonDo580/bookmark-manager/internal/repository"
	"github.com/SonDo580/bookmark-manager/internal/repository/cache"
	"github.com/SonDo580/bookmark-manager/internal/repository/ratelimit"
	"github.com/SonDo580/bookmark-manager/internal/service"
	"github.com/SonDo580/bookmark-manager/pkg/jwtutils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "github.com/SonDo580/bookmark-manager/docs"
)

type Engine interface {
	Start() error
	ServeHTTP(w http.ResponseWriter, req *http.Request)
}

type engine struct {
	app          *gin.Engine
	cfg          *config.Config
	redisClient  *redis.Client
	db           *gorm.DB
	jwtGenerator jwtutils.JWTGenerator
	jwtValidator jwtutils.JWTValidator
}

func NewEngine(
	cfg *config.Config,
	redisClient *redis.Client,
	db *gorm.DB,
	jwtGenerator jwtutils.JWTGenerator,
	jwtValidator jwtutils.JWTValidator,
) Engine {
	e := &engine{
		app:          gin.Default(),
		cfg:          cfg,
		redisClient:  redisClient,
		db:           db,
		jwtGenerator: jwtGenerator,
		jwtValidator: jwtValidator,
	}

	e.initRoutes()

	return e
}

type handlers struct {
	healthHandler   handler.Health
	linkHandler     handler.ShortenURL
	userHandler     handler.UserHandler
	bookmarkHandler handler.BookmarkHandler
}

func (e *engine) initHandlers() *handlers {
	healthSvc := service.NewHealth(e.redisClient)
	healthHandler := handler.NewHealth(e.cfg, healthSvc)

	urlStorageRepo := repository.NewURLStorage(e.redisClient)
	bookmarkRepo := repository.NewBookmarkRepository(e.db)
	shortenURLSvc := service.NewShortenURL(urlStorageRepo, bookmarkRepo)
	shortenURLHandler := handler.NewShortenURL(shortenURLSvc)

	userRepo := repository.NewUserRepository(e.db)
	userSvc := service.NewUserService(userRepo, e.jwtGenerator, e.cfg)
	userHandler := handler.NewUserHandler(userSvc)

	cache := cache.NewRedisDB(e.redisClient)
	bookmarkSvc := service.NewBookmarkService(bookmarkRepo)
	bookmarkSvcWithCache := service.NewBookmarkServiceWithCache(bookmarkSvc, cache)
	bookmarkHandler := handler.NewBookmarkHandler(bookmarkSvcWithCache)

	return &handlers{
		healthHandler:   healthHandler,
		linkHandler:     shortenURLHandler,
		userHandler:     userHandler,
		bookmarkHandler: bookmarkHandler,
	}
}

type middlewares struct {
	jwtAuth   gin.HandlerFunc
	rateLimit gin.HandlerFunc
}

func (e *engine) initMiddlewares() *middlewares {
	jwtMiddleware := middleware.NewJWTMiddleware(e.jwtValidator)

	limiter := ratelimit.NewFixedWindowLimiter(e.redisClient)
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(limiter)

	return &middlewares{
		jwtAuth:   jwtMiddleware.Auth(),
		rateLimit: rateLimitMiddleware.Limit(20, 10*time.Second),
	}
}

func (e *engine) initRoutes() {
	allHandlers := e.initHandlers()
	allMiddlewares := e.initMiddlewares()

	docs.SwaggerInfo.BasePath = e.cfg.BasePath
	e.app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	e.app.GET("/health-check", allHandlers.healthHandler.HealthCheck)

	v1Routes := e.app.Group("/v1")
	{
		linkRoutes := v1Routes.Group("/links")
		{
			linkRoutes.POST("/shorten", allHandlers.linkHandler.CreateShortenedLink)
			linkRoutes.GET("/redirect/:code", allHandlers.linkHandler.Redirect)
		}

		userRoutes := v1Routes.Group("/users")
		{
			userRoutes.POST("/register", allHandlers.userHandler.Register)
			userRoutes.POST("/login", allHandlers.userHandler.Login)
		}
	}

	privateV1Routes := e.app.Group("/v1",
		allMiddlewares.jwtAuth,
		allMiddlewares.rateLimit,
	)
	{
		selfInfoRoutes := privateV1Routes.Group("/self/info")
		{
			selfInfoRoutes.GET("", allHandlers.userHandler.GetSelfInfo)
			selfInfoRoutes.PUT("", allHandlers.userHandler.EditSelfInfo)
		}

		bookmarkRoutes := privateV1Routes.Group("/bookmarks")
		{
			bookmarkRoutes.POST("", allHandlers.bookmarkHandler.AddBookmark)
			bookmarkRoutes.GET("", allHandlers.bookmarkHandler.GetBookmarks)
		}
	}
}

func (e *engine) Start() error {
	return e.app.Run(fmt.Sprintf(":%d", e.cfg.Port))
}

func (e *engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	e.app.ServeHTTP(w, req)
}
