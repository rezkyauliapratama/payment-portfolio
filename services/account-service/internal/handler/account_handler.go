// Package handler exposes account-service HTTP endpoints.
package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/service"
)

type AccountHandler struct {
	svc    service.AccountService
	logger *logger.Logger
}

func NewAccountHandler(svc service.AccountService, log *logger.Logger) *AccountHandler {
	return &AccountHandler{svc: svc, logger: log}
}

// CreateAccount handles POST /accounts.
func (h *AccountHandler) CreateAccount(c *fiber.Ctx) error {
	var req dto.CreateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalidRequest, "invalid request body"))
	}
	if req.CustomerID == "" || req.AccountNumber == "" || req.AccountType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalidRequest, "customerId, accountNumber, accountType required"))
	}

	resp, err := h.svc.CreateAccount(c.Context(), &req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

// GetBalance handles GET /accounts/:id/balance.
func (h *AccountHandler) GetBalance(c *fiber.Ctx) error {
	resp, err := h.svc.GetBalance(c.Context(), c.Params("id"))
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(resp)
}

// CreateHold handles POST /accounts/:id/hold.
func (h *AccountHandler) CreateHold(c *fiber.Ctx) error {
	var req dto.CreateHoldRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalidRequest, "invalid request body"))
	}
	if req.Amount == "" || req.ReferenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalidRequest, "amount and referenceId required"))
	}

	resp, err := h.svc.CreateHold(c.Context(), c.Params("id"), &req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

// Debit handles POST /accounts/:id/debit.
func (h *AccountHandler) Debit(c *fiber.Ctx) error {
	var req dto.DebitRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalidRequest, "invalid request body"))
	}
	if req.Amount == "" || req.TransactionID == "" || req.HoldID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalidRequest, "amount, transactionId, holdId required"))
	}

	resp, err := h.svc.Debit(c.Context(), c.Params("id"), &req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(resp)
}

// Credit handles POST /accounts/:id/credit.
func (h *AccountHandler) Credit(c *fiber.Ctx) error {
	var req dto.CreditRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalidRequest, "invalid request body"))
	}
	if req.Amount == "" || req.TransactionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(errorBody(dto.ErrInvalidRequest, "amount and transactionId required"))
	}

	resp, err := h.svc.Credit(c.Context(), c.Params("id"), &req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(resp)
}

// ReleaseHold handles DELETE /accounts/:id/hold/:holdId (compensation).
func (h *AccountHandler) ReleaseHold(c *fiber.Ctx) error {
	resp, err := h.svc.ReleaseHold(c.Context(), c.Params("id"), c.Params("holdId"))
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(resp)
}

func mapServiceError(c *fiber.Ctx, err error) error {
	msg := err.Error()
	code := dto.ErrInvalidRequest
	status := fiber.StatusBadRequest

	switch {
	case strings.HasPrefix(msg, dto.ErrAccountNotFound):
		status = fiber.StatusNotFound
		code = dto.ErrAccountNotFound
	case strings.HasPrefix(msg, dto.ErrInsufficientBalance):
		status = fiber.StatusConflict
		code = dto.ErrInsufficientBalance
	case strings.HasPrefix(msg, dto.ErrDuplicateAccount):
		status = fiber.StatusConflict
		code = dto.ErrDuplicateAccount
	case strings.HasPrefix(msg, dto.ErrDuplicateHoldRef):
		status = fiber.StatusConflict
		code = dto.ErrDuplicateHoldRef
	case strings.HasPrefix(msg, dto.ErrHoldMissing):
		status = fiber.StatusConflict
		code = dto.ErrHoldMissing
	case strings.HasPrefix(msg, dto.ErrDebitMismatch):
		status = fiber.StatusConflict
		code = dto.ErrDebitMismatch
	default:
		status = fiber.StatusInternalServerError
		code = "ACC-E500"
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
