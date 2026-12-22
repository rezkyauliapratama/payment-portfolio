// Package service implements payment-gateway orchestration (ADR-001).
//
// M1 flow (sequential Go function, explicit compensation, no workflow engine):
//
//	1. idempotency check (replay stored response on hit)
//	2. create transfer PENDING
//	3. Account.Hold  (on error -> FAILED)
//	4. Fee.Calculate
//	5. Rail.Transfer (initiate, async rail)
//	6. poll rail status (PENDING/PROCESSING -> COMPLETED/FAILED)
//	7. on COMPLETED: Account.Debit(+release hold) -> Ledger.PostJournal -> notify (async) -> COMPLETED
//	8. on FAILED: Account.ReleaseHold -> FAILED
//	9. debit/journal errors: release hold / reversal + credit rollback -> COMPENSATED
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/libs/uuid"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/client"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/models"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/repository"
)

type GatewayService interface {
	CreateTransfer(ctx context.Context, idempotencyKey string, req *dto.CreateTransferRequest) (*dto.TransferResponse, error)
	GetTransfer(ctx context.Context, id string) (*dto.TransferResponse, error)
}

// Dependency interfaces (WP4): the concrete HTTP clients in internal/client
// satisfy these signatures, which lets unit tests inject fakes without a
// network. Behavior of the orchestration itself is unchanged.
type accountAPI interface {
	CreateHold(ctx context.Context, accountID, amount, referenceID string) (*client.HoldResult, error)
	Debit(ctx context.Context, accountID, amount, holdID, txnID string) error
	ReleaseHold(ctx context.Context, accountID, holdID string) error
	Credit(ctx context.Context, accountID, amount, txnID string) error
}

type feeAPI interface {
	Calculate(ctx context.Context, txnType, amount, currency, destBank string) (*client.FeeResult, error)
}

type ledgerAPI interface {
	PostJournal(ctx context.Context, txnID, txnType, description string, entries []client.JournalEntryInput) (string, error)
	Reversal(ctx context.Context, journalID, reversalTxnID string) error
}

type railAPI interface {
	Transfer(ctx context.Context, req *client.RailTransferRequest) (*client.RailTransferResult, error)
	Status(ctx context.Context, transactionID string) (*client.RailStatusResult, error)
}

type notifyAPI interface {
	SendTransferNotification(ctx context.Context, recipientID, message string) error
}

type gatewayService struct {
	repo    repository.TransferRepository
	cfg     *config.Config
	logger  *logger.Logger
	account accountAPI
	ledger  ledgerAPI
	fee     feeAPI
	rail    railAPI
	notify  notifyAPI
}

func NewGatewayService(
	repo repository.TransferRepository,
	cfg *config.Config,
	log *logger.Logger,
	account accountAPI,
	ledger ledgerAPI,
	fee feeAPI,
	rail railAPI,
	notify notifyAPI,
) GatewayService {
	return &gatewayService{
		repo: repo, cfg: cfg, logger: log,
		account: account, ledger: ledger, fee: fee, rail: rail, notify: notify,
	}
}

func (s *gatewayService) CreateTransfer(ctx context.Context, idempotencyKey string, req *dto.CreateTransferRequest) (*dto.TransferResponse, error) {
	// 1. Idempotency: replay stored response (ADR-007, GAP-01 lesson applied gateway-wide).
	if existing, err := s.repo.GetByIdempotencyKey(ctx, idempotencyKey); err == nil {
		s.logger.InfoContext("Idempotency key hit — replay", map[string]interface{}{
			"idempotencyKey": idempotencyKey, "transferId": existing.TransferID,
		})
		return toResponse(existing), nil
	}

	transferID := fmt.Sprintf("XFER-%s", uuid.Generate())
	currency := req.Currency
	if currency == "" {
		currency = "IDR"
	}
	transfer := &models.Transfer{
		TransferID:          transferID,
		IdempotencyKey:      idempotencyKey,
		SourceAccountID:     req.SourceAccountID,
		DestinationAccount:  req.DestinationAccountNumber,
		DestinationBankCode: req.DestinationBankCode,
		Amount:              req.Amount,
		Currency:            currency,
		Description:         req.Description,
		Status:              string(dto.StatusPending),
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	if err := s.repo.Create(ctx, transfer); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			if existing, gerr := s.repo.GetByIdempotencyKey(ctx, idempotencyKey); gerr == nil {
				return toResponse(existing), nil
			}
		}
		return nil, err
	}

	// 2. Hold funds.
	hold, err := s.account.CreateHold(ctx, req.SourceAccountID, req.Amount, transferID)
	if err != nil {
		s.logger.ErrorContext("Hold failed", err, map[string]interface{}{"transferId": transferID})
		_ = s.repo.UpdateStatus(ctx, transferID, string(dto.StatusFailed), dto.ErrInsufficient, "hold failed: "+err.Error())
		return s.build(transferID), nil
	}
	transfer.HoldID = hold.HoldID
	s.logger.InfoContext("Hold placed", map[string]interface{}{
		"transferId": transferID, "holdId": hold.HoldID, "amount": req.Amount,
	})

	// 3. Fee.
	feeResult, err := s.fee.Calculate(ctx, "INTER_BANK", req.Amount, currency, req.DestinationBankCode)
	if err != nil {
		s.logger.ErrorContext("Fee calculation failed", err, map[string]interface{}{"transferId": transferID})
		_ = s.account.ReleaseHold(ctx, req.SourceAccountID, hold.HoldID)
		_ = s.repo.UpdateStatus(ctx, transferID, string(dto.StatusFailed), "GW-E500", "fee failed")
		return s.build(transferID), nil
	}
	transfer.Fee = feeResult.TotalFee
	s.logger.InfoContext("Fee calculated", map[string]interface{}{
		"transferId": transferID, "fee": feeResult.TotalFee,
	})

	// 4. Rail transfer (initiate + poll).
	sourceBank := req.SourceBankCode
	if sourceBank == "" {
		sourceBank = "CENAIDJA"
	}
	sourceAccount := req.SourceAccountNumber
	if sourceAccount == "" {
		sourceAccount = req.SourceAccountID
	}
	rail, err := s.rail.Transfer(ctx, &client.RailTransferRequest{
		ReferenceID:         transferID,
		IdempotencyKey:      transferID, // deterministic per transfer (BR-6)
		SourceBankCode:      sourceBank,
		SourceAccountNumber: sourceAccount,
		DestBankCode:        req.DestinationBankCode,
		DestAccountNumber:   req.DestinationAccountNumber,
		Amount:              req.Amount,
		Currency:            currency,
		Description:         req.Description,
	})
	if err != nil {
		s.logger.ErrorContext("Rail initiate failed", err, map[string]interface{}{"transferId": transferID})
		_ = s.account.ReleaseHold(ctx, req.SourceAccountID, hold.HoldID)
		_ = s.repo.UpdateStatus(ctx, transferID, string(dto.StatusFailed), dto.ErrRailDown, "rail unavailable")
		return s.build(transferID), nil
	}
	_ = s.repo.UpdateAfterRail(ctx, transferID, string(dto.StatusProcessing), rail.TransactionID, hold.HoldID)

	// 5. Poll rail until COMPLETED/FAILED (BR-3: never blind-retry on timeout; re-query status).
	railStatus, err := s.pollRail(ctx, rail.TransactionID, transferID)
	if err != nil {
		s.logger.ErrorContext("Rail polling failed", err, map[string]interface{}{"transferId": transferID})
		_ = s.account.ReleaseHold(ctx, req.SourceAccountID, hold.HoldID)
		_ = s.repo.UpdateStatus(ctx, transferID, string(dto.StatusFailed), dto.ErrRailDown, "rail timeout")
		return s.build(transferID), nil
	}
	if railStatus != "COMPLETED" {
		// Rail explicitly failed: release hold, FAILED.
		s.logger.InfoContext("Rail transfer failed", map[string]interface{}{
			"transferId": transferID, "railStatus": railStatus,
		})
		_ = s.account.ReleaseHold(ctx, req.SourceAccountID, hold.HoldID)
		_ = s.repo.UpdateStatus(ctx, transferID, string(dto.StatusFailed), "GW-E409", "rail transfer failed")
		return s.build(transferID), nil
	}

	// 6. Debit source (atomic with hold release).
	if err := s.account.Debit(ctx, req.SourceAccountID, req.Amount, hold.HoldID, transferID); err != nil {
		s.logger.ErrorContext("Debit failed — compensating", err, map[string]interface{}{"transferId": transferID})
		_ = s.account.ReleaseHold(ctx, req.SourceAccountID, hold.HoldID)
		_ = s.repo.UpdateStatus(ctx, transferID, string(dto.StatusCompensated), "GW-E500", "debit failed")
		return s.build(transferID), nil
	}

	// 7. Post journal (double-entry: debit source, credit destination-settlement).
	journalID, err := s.ledger.PostJournal(ctx, transferID, "TRANSFER", "BI-FAST transfer",
		[]client.JournalEntryInput{
			{AccountID: req.SourceAccountID, EntryType: "DEBIT", Amount: req.Amount, Currency: currency},
			{AccountID: req.DestinationAccountNumber, EntryType: "CREDIT", Amount: req.Amount, Currency: currency},
		})
	if err != nil {
		// Compensation: reversal journal + credit rollback.
		s.logger.ErrorContext("Journal post failed — compensating", err, map[string]interface{}{"transferId": transferID})
		if journalID != "" {
			_ = s.ledger.Reversal(ctx, journalID, transferID+"-REV")
		}
		_ = s.account.Credit(ctx, req.SourceAccountID, req.Amount, transferID+"-ROLLBACK")
		_ = s.repo.UpdateStatus(ctx, transferID, string(dto.StatusCompensated), "GW-E500", "journal failed")
		return s.build(transferID), nil
	}
	s.logger.InfoContext("Journal posted", map[string]interface{}{
		"transferId": transferID, "journalId": journalID,
	})

	// 8. Notify (async, non-fatal).
	go func() {
		nctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.notify.SendTransferNotification(nctx, req.SourceAccountID,
			fmt.Sprintf("Transfer %s completed: %s %s", transferID, req.Amount, currency)); err != nil {
			s.logger.WarnContext("Notification send failed (non-fatal)", map[string]interface{}{
				"transferId": transferID, "error": err.Error(),
			})
		}
	}()

	_ = s.repo.UpdateCompleted(ctx, transferID, string(dto.StatusCompleted), feeResult.TotalFee)
	s.logger.InfoContext("Transfer COMPLETED", map[string]interface{}{
		"transferId": transferID, "amount": req.Amount, "fee": feeResult.TotalFee,
	})
	return s.build(transferID), nil
}

// pollRail polls Mock Rail until COMPLETED/FAILED or timeout.
func (s *gatewayService) pollRail(ctx context.Context, railTxnID, transferID string) (string, error) {
	deadline := time.Now().Add(s.cfg.RailTimeout)
	for time.Now().Before(deadline) {
		status, err := s.rail.Status(ctx, railTxnID)
		if err == nil {
			if status.Status == "COMPLETED" || status.Status == "FAILED" {
				return status.Status, nil
			}
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(s.cfg.RailPollEvery):
		}
	}
	return "", errors.New("rail poll timeout")
}

func (s *gatewayService) GetTransfer(ctx context.Context, id string) (*dto.TransferResponse, error) {
	t, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errors.New(dto.ErrNotFound + ": transfer not found")
	}
	if err != nil {
		return nil, err
	}
	return toResponse(t), nil
}

// build re-fetches a transfer and returns its response.
func (s *gatewayService) build(id string) *dto.TransferResponse {
	t, err := s.repo.GetByID(context.Background(), id)
	if err != nil {
		return &dto.TransferResponse{TransferID: id, Status: string(dto.StatusFailed)}
	}
	return toResponse(t)
}

func toResponse(t *models.Transfer) *dto.TransferResponse {
	r := &dto.TransferResponse{
		TransferID:          t.TransferID,
		Status:              t.Status,
		SourceAccountID:     t.SourceAccountID,
		DestinationAccount:  t.DestinationAccount,
		DestinationBankCode: t.DestinationBankCode,
		Amount:              t.Amount,
		Fee:                 t.Fee,
		Currency:            t.Currency,
		Description:         t.Description,
		FraudAssessmentID:   t.FraudAssessmentID,
		RailTransactionID: t.RailTransactionID,
		ErrorCode:           t.ErrorCode,
		ErrorMessage:        t.ErrorMessage,
		CreatedAt:           t.CreatedAt.Format(time.RFC3339),
		UpdatedAt:           t.UpdatedAt.Format(time.RFC3339),
	}
	if t.CompletedAt != nil {
		r.CompletedAt = t.CompletedAt.Format(time.RFC3339)
	}
	return r
}
