// Package service implements ledger-service business rules.
package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/libs/uuid"
	"github.com/rezkyauliapratama/payment-portfolio/services/ledger-service/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/ledger-service/internal/models"
	"github.com/rezkyauliapratama/payment-portfolio/services/ledger-service/internal/repository"
	"github.com/shopspring/decimal"
)

type LedgerService interface {
	PostJournal(ctx context.Context, req *dto.JournalEntryRequest) (*dto.JournalEntryResponse, error)
	GetJournal(ctx context.Context, journalID string) (*dto.JournalEntryResponse, error)
	GetBalance(ctx context.Context, accountID string) (*dto.BalanceResponse, error)
	GetTransactions(ctx context.Context, accountID string, limit, offset int) ([]*dto.JournalEntryResponse, error)
	// Reversal posts a REVERSAL journal with entries swapped (compensation). Never mutates.
	Reversal(ctx context.Context, originalJournalID, reversalTxnID string) (*dto.JournalEntryResponse, error)
}

type ledgerService struct {
	repo   repository.LedgerRepository
	logger *logger.Logger
}

func NewLedgerService(repo repository.LedgerRepository, log *logger.Logger) LedgerService {
	return &ledgerService{repo: repo, logger: log}
}

func (s *ledgerService) PostJournal(ctx context.Context, req *dto.JournalEntryRequest) (*dto.JournalEntryResponse, error) {
	if len(req.Entries) < 2 {
		return nil, errors.New(dto.ErrUnbalanced + ": journal must have at least 2 entries")
	}

	// App-level balance check (DB trigger is the backstop).
	sum := decimal.Zero
	for _, e := range req.Entries {
		amt, err := decimal.NewFromString(e.Amount)
		if err != nil || !amt.IsPositive() {
			return nil, errors.New(dto.ErrInvalid + ": invalid amount")
		}
		switch e.EntryType {
		case "DEBIT":
			sum = sum.Add(amt)
		case "CREDIT":
			sum = sum.Sub(amt)
		default:
			return nil, errors.New(dto.ErrInvalid + ": entryType must be DEBIT or CREDIT")
		}
	}
	if !sum.IsZero() {
		return nil, errors.New(dto.ErrUnbalanced + ": journal does not balance")
	}

	journal := &models.JournalEntry{
		JournalID:       fmt.Sprintf("JRN-%s", uuid.Generate()),
		TransactionID:   req.TransactionID,
		TransactionType: req.TransactionType,
		Description:     req.Description,
		Metadata:        map[string]any{},
		Entries:         make([]models.LedgerEntry, 0, len(req.Entries)),
	}
	for _, e := range req.Entries {
		journal.Entries = append(journal.Entries, models.LedgerEntry{
			EntryID:   fmt.Sprintf("ENT-%s", uuid.Generate()),
			AccountID: e.AccountID,
			EntryType: e.EntryType,
			Amount:    e.Amount,
			Currency:  e.Currency,
		})
	}

	if err := s.repo.CreateJournal(ctx, journal); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			// Idempotent replay: return the stored journal.
			existing, gerr := s.repo.GetByTransactionID(ctx, req.TransactionID)
			if gerr == nil {
				s.logger.InfoContext("Journal idempotent replay", map[string]interface{}{
					"transactionId": req.TransactionID, "journalId": existing.JournalID,
				})
				return toResponse(existing), nil
			}
			return nil, errors.New(dto.ErrDuplicate + ": duplicate transactionId")
		}
		return nil, err
	}
	return toResponse(journal), nil
}

func (s *ledgerService) GetJournal(ctx context.Context, journalID string) (*dto.JournalEntryResponse, error) {
	j, err := s.repo.GetJournal(ctx, journalID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errors.New(dto.ErrNotFound + ": journal not found")
	}
	if err != nil {
		return nil, err
	}
	return toResponse(j), nil
}

func (s *ledgerService) GetBalance(ctx context.Context, accountID string) (*dto.BalanceResponse, error) {
	balance, currency, err := s.repo.GetBalance(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return &dto.BalanceResponse{AccountID: accountID, Balance: balance, Currency: currency}, nil
}

func (s *ledgerService) GetTransactions(ctx context.Context, accountID string, limit, offset int) ([]*dto.JournalEntryResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	journals, err := s.repo.GetTransactions(ctx, accountID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]*dto.JournalEntryResponse, 0, len(journals))
	for _, j := range journals {
		full, err := s.repo.GetJournal(ctx, j.JournalID)
		if err != nil {
			continue
		}
		out = append(out, toResponse(full))
	}
	return out, nil
}

func (s *ledgerService) Reversal(ctx context.Context, originalJournalID, reversalTxnID string) (*dto.JournalEntryResponse, error) {
	original, err := s.repo.GetJournal(ctx, originalJournalID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errors.New(dto.ErrNotFound + ": original journal not found")
	}
	if err != nil {
		return nil, err
	}

	req := &dto.JournalEntryRequest{
		TransactionID:   reversalTxnID,
		TransactionType: "REVERSAL",
		Description:     "Reversal of " + original.JournalID,
	}
	for _, e := range original.Entries {
		swapped := "CREDIT"
		if e.EntryType == "CREDIT" {
			swapped = "DEBIT"
		}
		req.Entries = append(req.Entries, dto.EntryInput{
			AccountID: e.AccountID,
			EntryType: swapped,
			Amount:    e.Amount,
			Currency:  e.Currency,
		})
	}

	journal := &models.JournalEntry{
		JournalID:       fmt.Sprintf("JRN-%s", uuid.Generate()),
		TransactionID:   req.TransactionID,
		TransactionType: "REVERSAL",
		Description:     "Reversal of " + original.JournalID,
		Metadata:        map[string]any{"reverses": original.JournalID},
		Entries:         make([]models.LedgerEntry, 0, len(req.Entries)),
	}
	for _, e := range req.Entries {
		journal.Entries = append(journal.Entries, models.LedgerEntry{
			EntryID:   fmt.Sprintf("ENT-%s", uuid.Generate()),
			AccountID: e.AccountID,
			EntryType: e.EntryType,
			Amount:    e.Amount,
			Currency:  e.Currency,
		})
	}

	if err := s.repo.CreateJournal(ctx, journal); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			existing, _ := s.repo.GetByTransactionID(ctx, req.TransactionID)
			if existing != nil {
				return toResponse(existing), nil
			}
		}
		return nil, err
	}
	s.logger.InfoContext("Reversal journal posted", map[string]interface{}{
		"originalJournalId": originalJournalID, "reversalTxnId": reversalTxnID,
	})
	return toResponse(journal), nil
}

func toResponse(j *models.JournalEntry) *dto.JournalEntryResponse {
	resp := &dto.JournalEntryResponse{
		JournalID:       j.JournalID,
		TransactionID:   j.TransactionID,
		TransactionType: j.TransactionType,
		Description:     j.Description,
		PostedAt:        j.PostedAt.Format("2006-01-02T15:04:05Z07:00"),
		Entries:         make([]dto.LedgerEntryResponse, 0, len(j.Entries)),
	}
	for _, e := range j.Entries {
		resp.Entries = append(resp.Entries, dto.LedgerEntryResponse{
			EntryID:   e.EntryID,
			JournalID: e.JournalID,
			AccountID: e.AccountID,
			EntryType: e.EntryType,
			Amount:    e.Amount,
			Currency:  e.Currency,
		})
	}
	return resp
}
