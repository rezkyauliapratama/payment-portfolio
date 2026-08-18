// Fee Service — decouples fee logic from the Gateway (M1 stub-first).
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

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/libs/middleware"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/handler"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/service"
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
		ServiceName:  "fee-service",
		Version:      cfg.Version,
		EnableCaller: true,
	})
	log := logger.Get()
	log.InfoContext("Starting Fee Service", map[string]interface{}{
		"environment": cfg.Environment, "version": cfg.Version, "port": cfg.Server.Port,
	})

	svc := service.NewFeeService(cfg, log)
	hdl := handler.NewFeeHandler(svc, log)

	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	})
	app.Use(recover.New())
	app.Use(middleware.RequestID())
	app.Use(middleware.LoggingMiddleware())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "healthy", "service": "fee-service", "version": cfg.Version})
	})
	app.Get("/ready", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ready"})
	})

	api := app.Group("/api/v1")
	api.Post("/calculate", hdl.Calculate)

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
