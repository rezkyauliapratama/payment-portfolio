// Account Service — source of truth for account existence, balance, and holds.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/libs/middleware"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/handler"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/repository"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	logger.Initialize(logger.Config{
		LogLevel:     cfg.LogLevel,
		IsProduction: cfg.Environment == "production",
		ServiceName:  "account-service",
		Version:      cfg.Version,
		EnableCaller: true,
	})
	log := logger.Get()
	log.InfoContext("Starting Account Service", map[string]interface{}{
		"environment": cfg.Environment, "version": cfg.Version, "port": cfg.Server.Port,
	})

	db, err := connectDatabase(cfg, log)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}
	defer db.Close()

	repo := repository.NewAccountRepository(db, log)
	svc := service.NewAccountService(repo, cfg, log)
	hdl := handler.NewAccountHandler(svc, log)

	// Start hold sweeper (expires holds past TTL every 30s).
	svc.StartHoldSweeper(context.Background())

	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	})
	app.Use(recover.New())
	app.Use(middleware.RequestID())
	app.Use(middleware.LoggingMiddleware())
	app.Use(middleware.RateLimiter(middleware.RateLimitConfig{
		Enabled:           true,
		RequestsPerMinute: 1000,
		ErrorMessage:      "Too many requests. Please try again later.",
		ErrorCode:         "ACC-E429",
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "healthy", "service": "account-service", "version": cfg.Version})
	})
	app.Get("/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(c.Context()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	api := app.Group("/api/v1")
	api.Post("/accounts", hdl.CreateAccount)
	api.Get("/accounts/:id/balance", hdl.GetBalance)
	api.Post("/accounts/:id/hold", hdl.CreateHold)
	api.Post("/accounts/:id/debit", hdl.Debit)
	api.Post("/accounts/:id/credit", hdl.Credit)
	api.Delete("/accounts/:id/hold/:holdId", hdl.ReleaseHold)

	go func() {
		if err := app.Listen(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
			log.Fatal("Failed to start server", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = app.ShutdownWithContext(ctx)
	log.Info("Server stopped")
}

func connectDatabase(cfg *config.Config, log *logger.Logger) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), cfg.DB.URL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, err
	}
	log.InfoContext("Database connection pool initialized", map[string]interface{}{
		"url": cfg.DB.URL,
	})
	return pool, nil
}
