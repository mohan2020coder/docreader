package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/pkg/logger"
)

func NewPool(cfg *config.DatabaseConfig) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	connConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database URL: %w", err)
	}

	connConfig.MaxConns = 25
	connConfig.MinConns = 5
	connConfig.MaxConnLifetime = 1 * time.Hour
	connConfig.MaxConnIdleTime = 30 * time.Minute
	connConfig.HealthCheckPeriod = 5 * time.Minute

	var pool *pgxpool.Pool
	var lastErr error

	for attempt := 1; attempt <= 5; attempt++ {
		pool, err = pgxpool.NewWithConfig(ctx, connConfig)
		if err != nil {
			lastErr = err
			logger.Warn("Failed to create database pool, retrying...",
				logger.Int("attempt", attempt),
				logger.ErrorField(err),
			)
			time.Sleep(time.Duration(attempt*2) * time.Second)
			continue
		}

		err = pool.Ping(ctx)
		if err == nil {
			logger.Info("Database connection established",
				logger.String("host", cfg.Host),
				logger.Int("port", cfg.Port),
				logger.String("database", cfg.Name),
			)
			return pool, nil
		}

		lastErr = err
		pool.Close()
		logger.Warn("Failed to ping database, retrying...",
			logger.Int("attempt", attempt),
			logger.ErrorField(err),
		)
		time.Sleep(time.Duration(attempt*2) * time.Second)
	}

	return nil, fmt.Errorf("failed to connect to database after 5 attempts: %w", lastErr)
}

func RunMigrations(ctx context.Context, pool *pgxpool.Pool, migrations []byte) error {
	_, err := pool.Exec(ctx, string(migrations))
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	logger.Info("Database migrations executed successfully")
	return nil
}

func ClosePool(pool *pgxpool.Pool) {
	if pool != nil {
		pool.Close()
		logger.Info("Database connection pool closed")
	}
}
