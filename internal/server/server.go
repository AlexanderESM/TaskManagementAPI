package server

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"taskmanagementapi/internal/auth"
	"taskmanagementapi/internal/config"
	"taskmanagementapi/internal/middleware"
	"taskmanagementapi/internal/worker"
	pkglogger "taskmanagementapi/pkg/logger"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type App struct {
	DB     *sql.DB
	Redis  *redis.Client
	Logger *slog.Logger
	Tokens *auth.TokenManager
}

func New(cfg config.Config) (*http.Server, func(), error) {
	log := pkglogger.New()

	db, err := sql.Open("postgres", cfg.DB.DSN())
	if err != nil {
		return nil, nil, fmt.Errorf("open db: %w", err)
	}

	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(20)

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	app := &App{
		DB:     db,
		Redis:  redisClient,
		Logger: log,
		Tokens: auth.NewTokenManager(cfg.JWT.AccessSecret, cfg.JWT.RefreshSecret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL),
	}

	router := gin.New()
	router.Use(middleware.RequestID(), middleware.Logger(log), middleware.Recover(), middleware.CORS())

	registerRoutes(router, app, cfg)

	workerManager := worker.NewManager(log)
	workerManager.Add(worker.NewDeadlineWorker(db, cfg.Work.DeadlineInterval))
	workerManager.Add(worker.NewTokenCleanupWorker(db, cfg.Work.TokenCleanupInterval))
	workerManager.Start(context.Background())

	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      router,
		ReadTimeout:  cfg.App.ReadTimeout,
		WriteTimeout: cfg.App.WriteTimeout,
	}

	cleanup := func() {
		workerManager.Stop(context.Background())
		_ = redisClient.Close()
		_ = db.Close()
	}

	return srv, cleanup, nil
}
