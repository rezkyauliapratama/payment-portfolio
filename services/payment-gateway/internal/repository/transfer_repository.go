// Package repository implements payment-gateway data access (pgx).
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/models"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("duplicate")
)

type TransferRepository interface {
	Create(ctx context.Context, t *models.Transfer) error
	// GetByIdempotencyKey returns an existing transfer for replay (ADR-007).
	GetByIdempotencyKey(ctx context.Context, key string) (*models.Transfer, error)
	GetByID(ctx context.Context, id string) (*models.Transfer, error)
	UpdateStatus(ctx context.Context, id, status, errCode, errMsg string) error
	// UpdateAfterRail persists rail reference + processing state.
	UpdateAfterRail(ctx context.Context, id, status, railTxnID, holdID string) error
	// UpdateCompleted persists final COMPLETED state.
	UpdateCompleted(ctx context.Context, id, status, fee string) error
}

type transferRepository struct {
	db     *pgxpool.Pool
	logger *logger.Logger
}

func NewTransferRepository(db *pgxpool.Pool, log *logger.Logger) TransferRepository {
	return &transferRepository{db: db, logger: log}
}

const cols = `transfer_id, idempotency_key, source_account_id, destination_account_number,
	destination_bank_code, amount, fee, currency, description, status,
	fraud_assessment_id, rail_transaction_id, hold_id, error_code, error_message,
	created_at, updated_at, completed_at`

func scanTransfer(row pgx.Row) (*models.Transfer, error) {
	var t models.Transfer
	var completedAt *time.Time
	var description, fraudID, railID, holdID, errCode, errMsg *string
	err := row.Scan(&t.TransferID, &t.IdempotencyKey, &t.SourceAccountID,
		&t.DestinationAccount, &t.DestinationBankCode, &t.Amount, &t.Fee, &t.Currency,
		&description, &t.Status, &fraudID, &railID, &holdID, &errCode, &errMsg,
		&t.CreatedAt, &t.UpdatedAt, &completedAt)
	if err != nil {
		return nil, err
	}
	if description != nil {
		t.Description = *description
	}
	if fraudID != nil {
		t.FraudAssessmentID = *fraudID
	}
	if railID != nil {
		t.RailTransactionID = *railID
	}
	if holdID != nil {
		t.HoldID = *holdID
	}
	if errCode != nil {
		t.ErrorCode = *errCode
	}
	if errMsg != nil {
		t.ErrorMessage = *errMsg
	}
	t.CompletedAt = completedAt
	return &t, nil
}

func (r *transferRepository) Create(ctx context.Context, t *models.Transfer) error {
	fee := t.Fee
	if fee == "" {
		fee = "0.00" // fee is computed later in the flow; column is NUMERIC NOT NULL
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO transfers (transfer_id, idempotency_key, source_account_id,
			destination_account_number, destination_bank_code, amount, fee, currency,
			description, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		t.TransferID, t.IdempotencyKey, t.SourceAccountID, t.DestinationAccount,
		t.DestinationBankCode, t.Amount, fee, t.Currency, t.Description, t.Status)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicate
		}
		return fmt.Errorf("create transfer: %w", err)
	}
	return nil
}

func (r *transferRepository) GetByIdempotencyKey(ctx context.Context, key string) (*models.Transfer, error) {
	row := r.db.QueryRow(ctx, `SELECT `+cols+` FROM transfers WHERE idempotency_key=$1`, key)
	t, err := scanTransfer(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get by idempotency key: %w", err)
	}
	return t, nil
}

func (r *transferRepository) GetByID(ctx context.Context, id string) (*models.Transfer, error) {
	row := r.db.QueryRow(ctx, `SELECT `+cols+` FROM transfers WHERE transfer_id=$1`, id)
	t, err := scanTransfer(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get transfer: %w", err)
	}
	return t, nil
}

func (r *transferRepository) UpdateStatus(ctx context.Context, id, status, errCode, errMsg string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE transfers SET status=$2::varchar, error_code=$3::varchar, error_message=$4::text, updated_at=NOW(),
			completed_at = CASE WHEN $2::varchar IN ('COMPLETED','FAILED','COMPENSATED') THEN NOW() ELSE completed_at END
		WHERE transfer_id=$1::varchar`, id, status, errCode, errMsg)
	return err
}

func (r *transferRepository) UpdateAfterRail(ctx context.Context, id, status, railTxnID, holdID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE transfers SET status=$2, rail_transaction_id=$3, hold_id=$4, updated_at=NOW()
		WHERE transfer_id=$1`, id, status, railTxnID, holdID)
	return err
}

func (r *transferRepository) UpdateCompleted(ctx context.Context, id, status, fee string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE transfers SET status=$2, fee=$3, updated_at=NOW(), completed_at=NOW()
		WHERE transfer_id=$1`, id, status, fee)
	return err
}

func isUniqueViolation(err error) bool {
	s := err.Error()
	return contains(s, "23505") || contains(s, "unique")
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
