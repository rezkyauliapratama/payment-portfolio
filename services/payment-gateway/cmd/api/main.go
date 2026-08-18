// Payment Gateway — orchestrates one transfer across all other services (M1, ADR-001).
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
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/client"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/handler"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/repository"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/service"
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
		ServiceName:  "payment-gateway",
		Version:      cfg.Version,
		EnableCaller: true,
	})
	log := logger.Get()
	log.InfoContext("Starting Payment Gateway", map[string]interface{}{
		"environment": cfg.Environment, "version": cfg.Version, "port": cfg.Server.Port,
	})

	db, err := connectDatabase(cfg, log)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}
	defer db.Close()

	repo := repository.NewTransferRepository(db, log)

	account := client.NewAccountClient(cfg.AccountServiceURL, 5*time.Second)
	ledger := client.NewLedgerClient(cfg.LedgerServiceURL, 5*time.Second)
	fee := client.NewFeeClient(cfg.FeeServiceURL, 5*time.Second)
	bifast := client.NewBiFastClient(cfg.BiFastServiceURL, 10*time.Second)
	notify := client.NewNotificationClient(cfg.NotificationURL, 5*time.Second)

	svc := service.NewGatewayService(repo, cfg, log, account, ledger, fee, bifast, notify)
	hdl := handler.NewGatewayHandler(svc, log)

	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	})
	app.Use(recover.New())
	app.Use(middleware.RequestID())
	app.Use(middleware.LoggingMiddleware())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "healthy", "service": "payment-gateway", "version": cfg.Version})
	})
	app.Get("/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(c.Context()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	api := app.Group("/api/v1")
	api.Post("/transfers", hdl.CreateTransfer)
	api.Get("/transfers/:id", hdl.GetTransfer)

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
