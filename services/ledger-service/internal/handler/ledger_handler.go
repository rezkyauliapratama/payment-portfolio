// Package handler exposes ledger-service HTTP endpoints.
package handler

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/ledger-service/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/ledger-service/internal/service"
)

type LedgerHandler struct {
	svc    service.LedgerService
	logger *logger.Logger
}

func NewLedgerHandler(svc service.LedgerService, log *logger.Logger) *LedgerHandler {
	return &LedgerHandler{svc: svc, logger: log}
}

// PostJournal handles POST /journal-entries.
func (h *LedgerHandler) PostJournal(c *fiber.Ctx) error {
	var req dto.JournalEntryRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "invalid request body"))
	}
	if req.TransactionID == "" || len(req.Entries) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "transactionId and entries required"))
	}

	resp, err := h.svc.PostJournal(c.Context(), &req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

// GetJournal handles GET /journal-entries/:id.
func (h *LedgerHandler) GetJournal(c *fiber.Ctx) error {
	resp, err := h.svc.GetJournal(c.Context(), c.Params("id"))
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(resp)
}

// GetBalance handles GET /accounts/:id/balance (ledger-computed).
func (h *LedgerHandler) GetBalance(c *fiber.Ctx) error {
	resp, err := h.svc.GetBalance(c.Context(), c.Params("id"))
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(resp)
}

// GetTransactions handles GET /accounts/:id/transactions.
func (h *LedgerHandler) GetTransactions(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.GetTransactions(c.Context(), c.Params("id"), limit, offset)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(resp)
}

// Reversal handles POST /journal-entries/:id/reversal (compensation).
func (h *LedgerHandler) Reversal(c *fiber.Ctx) error {
	var req struct {
		ReversalTransactionID string `json:"reversalTransactionId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "invalid request body"))
	}
	if req.ReversalTransactionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalid, "reversalTransactionId required"))
	}
	resp, err := h.svc.Reversal(c.Context(), c.Params("id"), req.ReversalTransactionID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func mapServiceError(c *fiber.Ctx, err error) error {
	msg := err.Error()
	code := dto.ErrInvalid
	status := fiber.StatusBadRequest

	switch {
	case strings.HasPrefix(msg, dto.ErrNotFound):
		status = fiber.StatusNotFound
		code = dto.ErrNotFound
	case strings.HasPrefix(msg, dto.ErrUnbalanced):
		status = fiber.StatusUnprocessableEntity
		code = dto.ErrUnbalanced
	case strings.HasPrefix(msg, dto.ErrDuplicate):
		status = fiber.StatusConflict
		code = dto.ErrDuplicate
	default:
		status = fiber.StatusInternalServerError
		code = "LED-E500"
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
