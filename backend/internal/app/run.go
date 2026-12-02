package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"drbear/internal/config"
	"drbear/internal/handler"
	"drbear/internal/observability"
	"drbear/internal/repository"
	"drbear/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func Run(ctx context.Context, cfg config.Config) error {
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("configure PostgreSQL: %w", err)
	}
	defer db.Close()

	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = db.Ping(startup)
	cancel()
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	var cache service.Cache
	var publisher service.Events
	var updates handler.VisitUpdates
	var redisClient *redis.Client
	if cfg.RedisURL != "" {
		opts, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return errors.New("REDIS_URL is invalid")
		}
		opts.DialTimeout, opts.ReadTimeout, opts.WriteTimeout, opts.MaxRetries = time.Second, time.Second, time.Second, -1
		redisClient = redis.NewClient(opts)
		defer redisClient.Close()
		redisRepo := repository.NewRedis(redisClient)
		cache, publisher, updates = redisRepo, redisRepo, redisRepo
	}
	checkHealth := func(ctx context.Context) (map[string]string, error) {
		if err := db.Ping(ctx); err != nil {
			return nil, err
		}
		status := "disabled"
		if redisClient != nil {
			status = "available"
			if redisClient.Ping(ctx).Err() != nil {
				status = "unavailable"
			}
		}
		return map[string]string{"postgres": "available", "redis": status}, nil
	}
	booking := service.NewBooking(repository.NewPostgres(db), cache, publisher, cfg.ClinicZone)
	metrics := new(observability.HTTP)
	httpHandler := handler.New(booking, updates, checkHealth, cfg.SecureCookies)
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           metrics.Middleware(httpHandler.Routes(cfg.StaticDir, metrics)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverError := make(chan error, 1)
	go func() {
		slog.Info("api listening", "address", server.Addr)
		serverError <- server.ListenAndServe()
	}()
	select {
	case err := <-serverError:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return fmt.Errorf("shut down HTTP: %w", err)
		}
		return nil
	}
}
