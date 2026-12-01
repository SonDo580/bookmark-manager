package main

import (
	"github.com/SonDo580/bookmark-manager/internal/api"
	"github.com/SonDo580/bookmark-manager/internal/config"
	"github.com/SonDo580/bookmark-manager/internal/infrastructure"
	"github.com/SonDo580/bookmark-manager/pkg/logger"
	redisPkg "github.com/SonDo580/bookmark-manager/pkg/redis"
)

// @title           Bookmark Manager API
// @version         1.0.0
// @description		API for managing bookmark
// @BasePath  		/
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger.SetLogLevel(cfg.LogLevel)

	redisClient, err := redisPkg.NewClient("")
	if err != nil {
		panic(err)
	}
	defer redisClient.Close()

	db, err := infrastructure.CreateDBWithMigration()
	if err != nil {
		panic(err)
	}

	jwtGenerator, jwtValidator, err := infrastructure.CreateJWTUtils(cfg)
	if err != nil {
		panic(err)
	}

	app := api.NewEngine(cfg, redisClient, db, jwtGenerator, jwtValidator)
	err = app.Start()
	if err != nil {
		panic(err)
	}
}
