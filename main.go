package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/publio/meli-desafio/internal/config"
	"github.com/publio/meli-desafio/internal/handlers"
	"github.com/publio/meli-desafio/internal/middleware"
	"github.com/publio/meli-desafio/internal/repository"
	"github.com/publio/meli-desafio/internal/service"
	_ "modernc.org/sqlite"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	db, err := sql.Open("sqlite", cfg.Database.Path)
	if err != nil {
		logger.Error("cannot open db", "error", err)
		os.Exit(1)
	}

	db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		_ = db.Close()
		logger.Error("cannot enable WAL mode", "error", err)
		os.Exit(1)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		logger.Error("cannot ping db", "error", err)
		os.Exit(1)
	}

	queries := repository.New(db)
	productSvc := service.NewProduct(queries, cfg.Database.QueryTimeout)

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	router.Use(middleware.RateLimit(middleware.DefaultRateLimiterConfig()))
	handlers.NewProductsHandler(productSvc).RegisterRoutes(router)
	handlers.NewHealthHandler(db).RegisterRoutes(router)

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("server starting", "port", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", "error", err)
	}

	if err := db.Close(); err != nil {
		logger.Error("db close error", "error", err)
	}

	logger.Info("server stopped")
}
