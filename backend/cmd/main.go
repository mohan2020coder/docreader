package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/healthcheck"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/redis/go-redis/v9"

	"github.com/docreader/backend/internal/auth"
	"github.com/docreader/backend/internal/chat"
	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/internal/dashboard"
	"github.com/docreader/backend/internal/database"
	"github.com/docreader/backend/internal/documents"
	"github.com/docreader/backend/internal/knowledgebase"
	"github.com/docreader/backend/internal/organizations"
	"github.com/docreader/backend/internal/projects"
	"github.com/docreader/backend/internal/queue"
	"github.com/docreader/backend/internal/storage"
	"github.com/docreader/backend/internal/users"
	"github.com/docreader/backend/pkg/logger"
	"github.com/docreader/backend/pkg/responses"
)

func main() {
	cfg := config.Load()

	logger.Init(cfg.App.Env)
	defer logger.Sync()

	logger.Info("Starting DocReader backend",
		logger.String("env", cfg.App.Env),
		logger.Int("port", cfg.App.Port),
		logger.String("name", cfg.App.Name),
	)

	dbPool, err := database.NewPool(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", logger.ErrorField(err))
	}
	defer database.ClosePool(dbPool)

	migrationFiles := []string{
		"migrations/001_initial_schema.sql",
		"migrations/002_add_chunk_count.sql",
	}

	for _, file := range migrationFiles {
		migrationSQL, err := database.MigrationsFS.ReadFile(file)
		if err != nil {
			logger.Fatal("Failed to read migration", logger.String("file", file), logger.ErrorField(err))
		}
		if err := database.RunMigrations(context.Background(), dbPool, migrationSQL); err != nil {
			logger.Fatal("Failed to run migration", logger.String("file", file), logger.ErrorField(err))
		}
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Redis.Addr(),
		Password:     "",
		DB:           0,
		DialTimeout:  10 * time.Second,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		PoolSize:     20,
		MinIdleConns: 5,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Fatal("Failed to connect to Redis", logger.ErrorField(err))
	}
	logger.Info("Redis connection established")

	var storageDriver storage.Driver
	if cfg.StorageDriver == "minio" || cfg.StorageDriver == "s3" {
		driver, err := storage.NewMinIODriver(&cfg.MinIO)
		if err != nil {
			logger.Fatal("Failed to initialize MinIO storage", logger.ErrorField(err))
		}
		storageDriver = driver
	} else {
		logger.Fatal("Unsupported storage driver: " + cfg.StorageDriver)
	}

	jobQueue := queue.NewQueue(rdb, "docreader:jobs")

	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 300 * time.Second,
		IdleTimeout:  120 * time.Second,
		BodyLimit:    int(cfg.UploadMaxSize + 1024*1024),
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return responses.Error(c, code, err.Error())
		},
	})

	app.Use(requestid.New())
	app.Use(recover.New())
	app.Use(healthcheck.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
		AllowCredentials: false,
		MaxAge:           86400,
	}))

	loggerMiddleware := func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		logger.Info("HTTP request",
			logger.String("method", c.Method()),
			logger.String("path", c.Path()),
			logger.Int("status", c.Response().StatusCode()),
			logger.Duration("duration", duration),
			logger.String("ip", c.IP()),
			logger.String("request_id", c.GetRespHeader("X-Request-ID")),
		)
		return err
	}
	app.Use(loggerMiddleware)

	v1 := app.Group("/api/v1")

	v1.Get("/health", func(c *fiber.Ctx) error {
		return responses.Success(c, map[string]interface{}{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
			"version":   "1.0.0",
		})
	})

	authHandler := auth.NewHandler(dbPool, rdb, &cfg.JWT, cfg)
	authHandler.RegisterRoutes(v1)

	usersHandler := users.NewHandler(dbPool, &cfg.JWT)
	usersHandler.RegisterRoutes(v1)

	orgHandler := organizations.NewHandler(dbPool, &cfg.JWT)
	orgHandler.RegisterRoutes(v1)

	projectHandler := projects.NewHandler(dbPool, &cfg.JWT)
	projectHandler.RegisterRoutes(v1)

	docHandler := documents.NewHandler(dbPool, rdb, storageDriver, jobQueue, cfg)
	docHandler.RegisterRoutes(v1)

	kbHandler := knowledgebase.NewHandler(dbPool, cfg, jobQueue)
	kbHandler.RegisterRoutes(v1)

	chatHandler := chat.NewHandler(dbPool, rdb, cfg)
	chatHandler.RegisterRoutes(v1)

	dashHandler := dashboard.NewHandler(dbPool, &cfg.JWT)
	dashHandler.RegisterRoutes(v1)

	app.Static("/static", "./static")

	go func() {
		addr := cfg.App.Addr()
		logger.Info("Server starting", logger.String("address", addr))
		if err := app.Listen(addr); err != nil {
			logger.Fatal("Failed to start server", logger.ErrorField(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Info("Shutting down server", logger.String("signal", sig.String()))

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		logger.Error("Server forced to shutdown", logger.ErrorField(err))
	}

	database.ClosePool(dbPool)
	if err := rdb.Close(); err != nil {
		logger.Error("Failed to close Redis", logger.ErrorField(err))
	}

	logger.Info("Server stopped gracefully")
}
