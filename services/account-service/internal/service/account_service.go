// Package service implements account-service business rules.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/libs/uuid"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/models"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/repository"
	"github.com/shopspring/decimal"
)

type AccountService interface {
	CreateAccount(ctx context.Context, req *dto.CreateAccountRequest) (*dto.AccountResponse, error)
	GetBalance(ctx context.Context, accountID string) (*dto.AccountResponse, error)
	CreateHold(ctx context.Context, accountID string, req *dto.CreateHoldRequest) (*dto.HoldResponse, error)
	Debit(ctx context.Context, accountID string, req *dto.DebitRequest) (*dto.AccountResponse, error)
	Credit(ctx context.Context, accountID string, req *dto.CreditRequest) (*dto.AccountResponse, error)
	ReleaseHold(ctx context.Context, accountID, holdID string) (*dto.AccountResponse, error)
	StartHoldSweeper(ctx context.Context)
}

type accountService struct {
	repo   repository.AccountRepository
	cfg    *config.Config
	logger *logger.Logger
}

func NewAccountService(repo repository.AccountRepository, cfg *config.Config, log *logger.Logger) AccountService {
	return &accountService{repo: repo, cfg: cfg, logger: log}
}

func (s *accountService) CreateAccount(ctx context.Context, req *dto.CreateAccountRequest) (*dto.AccountResponse, error) {
	if req.Currency == "" {
		req.Currency = "IDR"
	}
	if req.InitialBalance == "" {
		req.InitialBalance = "0.00"
	}
	bal, err := decimal.NewFromString(req.InitialBalance)
	if err != nil || bal.IsNegative() {
		return nil, errors.New(dto.ErrInvalidRequest + ": invalid initialBalance")
	}

	acc := &models.Account{
		CustomerID:       req.CustomerID,
		AccountNumber:    req.AccountNumber,
		AccountType:      req.AccountType,
		Currency:         req.Currency,
		AvailableBalance: bal.StringFixed(2),
		HoldBalance:      "0.00",
		Status:           "ACTIVE",
		Version:          1,
	}
	if err := s.repo.Create(ctx, acc); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, errors.New(dto.ErrDuplicateAccount + ": account number already exists")
		}
		return nil, err
	}

	// Fetch generated id.
	created, err := s.repo.GetByNumber(ctx, req.AccountNumber)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext("Account created", map[string]interface{}{
		"accountId": created.AccountID, "customerId": req.CustomerID,
	})
	return toResponse(created), nil
}

func (s *accountService) GetBalance(ctx context.Context, accountID string) (*dto.AccountResponse, error) {
	acc, err := s.repo.GetByID(ctx, accountID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errors.New(dto.ErrAccountNotFound + ": account not found")
	}
	if err != nil {
		return nil, err
	}
	return toResponse(acc), nil
}

func (s *accountService) CreateHold(ctx context.Context, accountID string, req *dto.CreateHoldRequest) (*dto.HoldResponse, error) {
	// Idempotent replay on reference_id (ADR-007).
	if existing, err := s.repo.GetHoldByReference(ctx, accountID, req.ReferenceID); err == nil {
		s.logger.InfoContext("Hold reference replay", map[string]interface{}{
			"referenceId": req.ReferenceID, "holdId": existing.HoldID,
		})
		return &dto.HoldResponse{
			HoldID:    existing.HoldID,
			AccountID: accountID,
			Amount:    existing.Amount,
			ExpiresAt: existing.ExpiresAt.Format(time.RFC3339),
		}, nil
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil || !amount.IsPositive() {
		return nil, errors.New(dto.ErrInvalidRequest + ": invalid amount")
	}

	ttl := s.cfg.HoldDefaultTTLSeconds
	if req.ExpirySeconds != nil && *req.ExpirySeconds > 0 {
		ttl = *req.ExpirySeconds
	}

	hold := &models.Hold{
		HoldID:      fmt.Sprintf("HOLD-%s", uuid.Generate()),
		AccountID:   accountID,
		Amount:      amount.StringFixed(2),
		ReferenceID: req.ReferenceID,
		ExpiresAt:   time.Now().Add(time.Duration(ttl) * time.Second),
	}

	if err := s.repo.CreateHold(ctx, accountID, hold); err != nil {
		if errors.Is(err, repository.ErrBalance) {
			return nil, errors.New(dto.ErrInsufficientBalance + ": insufficient available balance")
		}
		if errors.Is(err, repository.ErrHoldRefExists) {
			return nil, errors.New(dto.ErrDuplicateHoldRef + ": referenceId already has an active hold")
		}
		return nil, err
	}

	s.logger.InfoContext("Hold created", map[string]interface{}{
		"holdId": hold.HoldID, "accountId": accountID, "amount": hold.Amount,
	})
	return &dto.HoldResponse{
		HoldID:    hold.HoldID,
		AccountID: accountID,
		Amount:    hold.Amount,
		ExpiresAt: hold.ExpiresAt.Format(time.RFC3339),
	}, nil
}

func (s *accountService) Debit(ctx context.Context, accountID string, req *dto.DebitRequest) (*dto.AccountResponse, error) {
	if _, err := decimal.NewFromString(req.Amount); err != nil {
		return nil, errors.New(dto.ErrInvalidRequest + ": invalid amount")
	}
	acc, err := s.repo.DebitAndReleaseHold(ctx, accountID, req.HoldID, req.Amount, req.TransactionID, req.Description)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errors.New(dto.ErrHoldMissing + ": hold not found")
	}
	if errors.Is(err, repository.ErrHoldInUse) {
		return nil, errors.New(dto.ErrHoldMissing + ": hold already released")
	}
	if errors.Is(err, repository.ErrDebitMismatch) {
		return nil, errors.New(dto.ErrDebitMismatch + ": debit amount != held amount")
	}
	if errors.Is(err, repository.ErrBalance) {
		return nil, errors.New(dto.ErrInsufficientBalance + ": insufficient balance")
	}
	if err != nil {
		return nil, err
	}
	return toResponse(acc), nil
}

func (s *accountService) Credit(ctx context.Context, accountID string, req *dto.CreditRequest) (*dto.AccountResponse, error) {
	if _, err := decimal.NewFromString(req.Amount); err != nil {
		return nil, errors.New(dto.ErrInvalidRequest + ": invalid amount")
	}
	acc, err := s.repo.Credit(ctx, accountID, req.Amount, req.TransactionID, req.Description)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errors.New(dto.ErrAccountNotFound + ": account not found")
	}
	if err != nil {
		return nil, err
	}
	return toResponse(acc), nil
}

func (s *accountService) ReleaseHold(ctx context.Context, accountID, holdID string) (*dto.AccountResponse, error) {
	acc, err := s.repo.ReleaseHold(ctx, accountID, holdID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errors.New(dto.ErrHoldMissing + ": hold not found")
	}
	if err != nil {
		return nil, err
	}
	return toResponse(acc), nil
}

func (s *accountService) StartHoldSweeper(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(s.cfg.HoldSweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				ids, err := s.repo.ExpireHolds(ctx)
				if err != nil {
					s.logger.WarnContext("Hold sweep error", map[string]interface{}{"error": err.Error()})
					continue
				}
				if len(ids) > 0 {
					s.logger.InfoContext("Hold sweep released expired holds", map[string]interface{}{
						"count": len(ids), "holdIds": ids,
					})
				}
			}
		}
	}()
}

func toResponse(a *models.Account) *dto.AccountResponse {
	return &dto.AccountResponse{
		AccountID:        a.AccountID,
		AccountNumber:    a.AccountNumber,
		AccountType:      a.AccountType,
		Currency:         a.Currency,
		AvailableBalance: a.AvailableBalance,
		HoldBalance:      a.HoldBalance,
		Status:           a.Status,
		Version:          a.Version,
	}
}
