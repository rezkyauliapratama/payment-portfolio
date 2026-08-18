// Package handler exposes fee-service HTTP endpoints.
package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/service"
)

type FeeHandler struct {
	svc    service.FeeService
	logger *logger.Logger
}

func NewFeeHandler(svc service.FeeService, log *logger.Logger) *FeeHandler {
	return &FeeHandler{svc: svc, logger: log}
}

// Calculate handles POST /calculate.
func (h *FeeHandler) Calculate(c *fiber.Ctx) error {
	var req dto.CalculateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "invalid request body"))
	}
	if req.TransactionType == "" || req.Amount == "" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "transactionType and amount required"))
	}
	if req.TransactionType != "INTER_BANK" && req.TransactionType != "INTRA_BANK" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "transactionType must be INTER_BANK or INTRA_BANK"))
	}
	if req.Currency == "" {
		req.Currency = "IDR"
	}

	resp, err := h.svc.Calculate(c.Context(), &req)
	if err != nil {
		msg := err.Error()
		if strings.HasPrefix(msg, dto.ErrInvalid) {
			return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, msg))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(errorBody("FEE-E500", msg))
	}
	return c.JSON(resp)
}

func errorBody(code, message string) fiber.Map {
	return fiber.Map{
		"success":       false,
		"error":         message,
		"response_code": code,
	}
}
