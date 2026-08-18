// Package repository implements account-service data access (pgx).
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/models"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrDuplicate     = errors.New("duplicate")
	ErrHoldInUse     = errors.New("hold already released")
	ErrBalance       = errors.New("insufficient balance")
	ErrOptimistic    = errors.New("optimistic lock conflict")
	ErrHoldRefExists = errors.New("hold reference exists")
	ErrDebitMismatch = errors.New("debit amount != held amount")
)

type AccountRepository interface {
	Create(ctx context.Context, acc *models.Account) error
	GetByID(ctx context.Context, id string) (*models.Account, error)
	GetByNumber(ctx context.Context, number string) (*models.Account, error)
	// UpdateWithVersion does a guarded write: WHERE account_id=$id AND version=$expected.
	UpdateWithVersion(ctx context.Context, acc *models.Account, expectedVersion int) error
	// CreateHold inserts a hold and increments hold_balance atomically.
	CreateHold(ctx context.Context, accountID string, hold *models.Hold) error
	GetHold(ctx context.Context, accountID, holdID string) (*models.Hold, error)
	GetHoldByReference(ctx context.Context, accountID, referenceID string) (*models.Hold, error)
	// DebitAndReleaseHold debits and releases a hold in ONE transaction.
	DebitAndReleaseHold(ctx context.Context, accountID, holdID, amount, txnID, description string) (*models.Account, error)
	// Credit adds funds.
	Credit(ctx context.Context, accountID, amount, txnID, description string) (*models.Account, error)
	// ReleaseHold releases a hold without debit (compensation). Idempotent.
	ReleaseHold(ctx context.Context, accountID, holdID string) (*models.Account, error)
	// ExpireHolds releases holds past expires_at and returns released hold ids.
	ExpireHolds(ctx context.Context) ([]string, error)
}

type accountRepository struct {
	db     *pgxpool.Pool
	logger *logger.Logger
}

func NewAccountRepository(db *pgxpool.Pool, log *logger.Logger) AccountRepository {
	return &accountRepository{db: db, logger: log}
}

const accountCols = `account_id, customer_id, account_number, account_type, currency,
	available_balance, hold_balance, status, version, created_at, updated_at`

func scanAccount(row pgx.Row) (*models.Account, error) {
	var a models.Account
	err := row.Scan(&a.AccountID, &a.CustomerID, &a.AccountNumber, &a.AccountType,
		&a.Currency, &a.AvailableBalance, &a.HoldBalance, &a.Status, &a.Version,
		&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *accountRepository) Create(ctx context.Context, acc *models.Account) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO accounts (customer_id, account_number, account_type, currency, available_balance, hold_balance, status, version)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		acc.CustomerID, acc.AccountNumber, acc.AccountType, acc.Currency,
		acc.AvailableBalance, acc.HoldBalance, acc.Status, acc.Version)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicate
		}
		return fmt.Errorf("create account: %w", err)
	}
	return nil
}

func (r *accountRepository) GetByID(ctx context.Context, id string) (*models.Account, error) {
	row := r.db.QueryRow(ctx, `SELECT `+accountCols+` FROM accounts WHERE account_id=$1`, id)
	acc, err := scanAccount(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get account by id: %w", err)
	}
	return acc, nil
}

func (r *accountRepository) GetByNumber(ctx context.Context, number string) (*models.Account, error) {
	row := r.db.QueryRow(ctx, `SELECT `+accountCols+` FROM accounts WHERE account_number=$1`, number)
	acc, err := scanAccount(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get account by number: %w", err)
	}
	return acc, nil
}

func (r *accountRepository) UpdateWithVersion(ctx context.Context, acc *models.Account, expectedVersion int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE accounts SET available_balance=$1, hold_balance=$2, status=$3, version=version+1, updated_at=NOW()
		WHERE account_id=$4 AND version=$5`,
		acc.AvailableBalance, acc.HoldBalance, acc.Status, acc.AccountID, expectedVersion)
	if err != nil {
		return fmt.Errorf("update account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrOptimistic
	}
	acc.Version = expectedVersion + 1
	return nil
}

func (r *accountRepository) CreateHold(ctx context.Context, accountID string, hold *models.Hold) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Guard: reference_id must be unique for active holds.
	var exists bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM account_holds WHERE reference_id=$1 AND NOT released)`,
		hold.ReferenceID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return ErrHoldRefExists
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO account_holds (hold_id, account_id, amount, reference_id, expires_at, released)
		VALUES ($1,$2,$3,$4,$5,FALSE)`,
		hold.HoldID, accountID, hold.Amount, hold.ReferenceID, hold.ExpiresAt); err != nil {
		return fmt.Errorf("insert hold: %w", err)
	}

	// Atomically move funds into hold_balance, guarded by available_balance >= 0.
	tag, err := tx.Exec(ctx, `
		UPDATE accounts SET hold_balance = hold_balance + $2::numeric,
			available_balance = available_balance - $2::numeric,
			version = version + 1, updated_at = NOW()
		WHERE account_id = $1 AND available_balance >= $2::numeric`,
		accountID, hold.Amount)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrBalance
	}

	return tx.Commit(ctx)
}

func (r *accountRepository) GetHold(ctx context.Context, accountID, holdID string) (*models.Hold, error) {
	row := r.db.QueryRow(ctx, `
		SELECT hold_id, account_id, amount, reference_id, expires_at, released, created_at
		FROM account_holds WHERE hold_id=$1 AND account_id=$2`, holdID, accountID)
	var h models.Hold
	if err := row.Scan(&h.HoldID, &h.AccountID, &h.Amount, &h.ReferenceID, &h.ExpiresAt, &h.Released, &h.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get hold: %w", err)
	}
	return &h, nil
}

func (r *accountRepository) GetHoldByReference(ctx context.Context, accountID, referenceID string) (*models.Hold, error) {
	row := r.db.QueryRow(ctx, `
		SELECT hold_id, account_id, amount, reference_id, expires_at, released, created_at
		FROM account_holds WHERE reference_id=$1 AND account_id=$2 AND NOT released LIMIT 1`, referenceID, accountID)
	var h models.Hold
	if err := row.Scan(&h.HoldID, &h.AccountID, &h.Amount, &h.ReferenceID, &h.ExpiresAt, &h.Released, &h.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get hold by reference: %w", err)
	}
	return &h, nil
}

func (r *accountRepository) DebitAndReleaseHold(ctx context.Context, accountID, holdID, amount, txnID, description string) (*models.Account, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Lock hold row.
	var heldAmount string
	var released bool
	err = tx.QueryRow(ctx, `
		SELECT amount, released FROM account_holds WHERE hold_id=$1 AND account_id=$2 FOR UPDATE`,
		holdID, accountID).Scan(&heldAmount, &released)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if released {
		return nil, ErrHoldInUse
	}
	if heldAmount != amount {
		return nil, ErrDebitMismatch
	}

	// Mark hold released.
	if _, err := tx.Exec(ctx, `UPDATE account_holds SET released=TRUE WHERE hold_id=$1`, holdID); err != nil {
		return nil, err
	}

	// Debit: reduce hold_balance (the funds were already moved to hold at creation).
	tag, err := tx.Exec(ctx, `
		UPDATE accounts SET hold_balance = hold_balance - $2::numeric,
			version = version + 1, updated_at = NOW()
		WHERE account_id = $1 AND hold_balance >= $2::numeric`,
		accountID, amount)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrBalance
	}

	var acc models.Account
	if err := tx.QueryRow(ctx, `SELECT `+accountCols+` FROM accounts WHERE account_id=$1`, accountID).
		Scan(&acc.AccountID, &acc.CustomerID, &acc.AccountNumber, &acc.AccountType,
			&acc.Currency, &acc.AvailableBalance, &acc.HoldBalance, &acc.Status, &acc.Version,
			&acc.CreatedAt, &acc.UpdatedAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	r.logger.InfoContext("Debit executed, hold released", map[string]interface{}{
		"accountId": accountID, "holdId": holdID, "amount": amount, "transactionId": txnID,
	})
	return &acc, nil
}

func (r *accountRepository) Credit(ctx context.Context, accountID, amount, txnID, description string) (*models.Account, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE accounts SET available_balance = available_balance + $2::numeric,
			version = version + 1, updated_at = NOW()
		WHERE account_id = $1`,
		accountID, amount)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	acc, err := r.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	r.logger.InfoContext("Credit executed", map[string]interface{}{
		"accountId": accountID, "amount": amount, "transactionId": txnID,
	})
	return acc, nil
}

func (r *accountRepository) ReleaseHold(ctx context.Context, accountID, holdID string) (*models.Account, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var heldAmount string
	var released bool
	err = tx.QueryRow(ctx, `
		SELECT amount, released FROM account_holds WHERE hold_id=$1 AND account_id=$2 FOR UPDATE`,
		holdID, accountID).Scan(&heldAmount, &released)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if released {
		// Idempotent: already released -> return current account state.
		acc, err := r.GetByID(ctx, accountID)
		if err != nil {
			return nil, err
		}
		_ = tx.Rollback(ctx)
		return acc, nil
	}

	if _, err := tx.Exec(ctx, `UPDATE account_holds SET released=TRUE WHERE hold_id=$1`, holdID); err != nil {
		return nil, err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE accounts SET hold_balance = hold_balance - $2::numeric,
			available_balance = available_balance + $2::numeric,
			version = version + 1, updated_at = NOW()
		WHERE account_id = $1`,
		accountID, heldAmount)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}

	var acc models.Account
	if err := tx.QueryRow(ctx, `SELECT `+accountCols+` FROM accounts WHERE account_id=$1`, accountID).
		Scan(&acc.AccountID, &acc.CustomerID, &acc.AccountNumber, &acc.AccountType,
			&acc.Currency, &acc.AvailableBalance, &acc.HoldBalance, &acc.Status, &acc.Version,
			&acc.CreatedAt, &acc.UpdatedAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	r.logger.InfoContext("Hold released (compensation)", map[string]interface{}{
		"accountId": accountID, "holdId": holdID, "amount": heldAmount,
	})
	return &acc, nil
}

func (r *accountRepository) ExpireHolds(ctx context.Context) ([]string, error) {
	rows, err := r.db.Query(ctx, `
		SELECT hold_id FROM account_holds
		WHERE NOT released AND expires_at < NOW()
		FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		// Find account for the hold, then release.
		var accountID string
		if err := r.db.QueryRow(ctx, `SELECT account_id FROM account_holds WHERE hold_id=$1`, id).Scan(&accountID); err != nil {
			continue
		}
		if _, err := r.ReleaseHold(ctx, accountID, id); err != nil {
			r.logger.WarnContext("Failed to expire hold", map[string]interface{}{"holdId": id, "error": err.Error()})
		}
	}
	return ids, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && (containsStr(err.Error(), "unique") || containsStr(err.Error(), "23505"))
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
