// Package handler exposes payment-gateway HTTP endpoints.
package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/service"
)

type GatewayHandler struct {
	svc    service.GatewayService
	logger *logger.Logger
}

func NewGatewayHandler(svc service.GatewayService, log *logger.Logger) *GatewayHandler {
	return &GatewayHandler{svc: svc, logger: log}
}

// CreateTransfer handles POST /transfers (Idempotency-Key required).
func (h *GatewayHandler) CreateTransfer(c *fiber.Ctx) error {
	idemKey := c.Get("Idempotency-Key")
	if idemKey == "" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "Idempotency-Key header required"))
	}

	var req dto.CreateTransferRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "invalid request body"))
	}
	if req.SourceAccountID == "" || req.DestinationAccountNumber == "" || req.DestinationBankCode == "" || req.Amount == "" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "sourceAccountId, destinationAccountNumber, destinationBankCode, amount required"))
	}

	resp, err := h.svc.CreateTransfer(c.Context(), idemKey, &req)
	if err != nil {
		return mapServiceError(c, err)
	}
	// 202 PROCESSING / 200 replay — both carry the body; use 202 for new, 200 for replay handled by svc via status.
	if resp.Status == string(dto.StatusCompleted) {
		return c.JSON(resp)
	}
	return c.Status(fiber.StatusAccepted).JSON(resp)
}

// GetTransfer handles GET /transfers/:id.
func (h *GatewayHandler) GetTransfer(c *fiber.Ctx) error {
	resp, err := h.svc.GetTransfer(c.Context(), c.Params("id"))
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(resp)
}

func mapServiceError(c *fiber.Ctx, err error) error {
	msg := err.Error()
	code := dto.ErrInvalid
	status := fiber.StatusBadRequest

	switch {
	case strings.HasPrefix(msg, dto.ErrNotFound):
		status = fiber.StatusNotFound
		code = dto.ErrNotFound
	case strings.HasPrefix(msg, dto.ErrFraudDeny):
		status = fiber.StatusPaymentRequired
		code = dto.ErrFraudDeny
	case strings.HasPrefix(msg, dto.ErrInsufficient):
		status = fiber.StatusConflict
		code = dto.ErrInsufficient
	case strings.HasPrefix(msg, dto.ErrRailDown):
		status = fiber.StatusServiceUnavailable
		code = dto.ErrRailDown
	default:
		status = fiber.StatusInternalServerError
		code = "GW-E500"
	}

	return c.Status(status).JSON(errorBody(code, msg))
}

func errorBody(code, message string) fiber.Map {
	return fiber.Map{
		"success":       false,
		"error":         message,
		"response_code": code,
	}
}
