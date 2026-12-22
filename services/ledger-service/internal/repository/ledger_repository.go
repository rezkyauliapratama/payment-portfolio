// Package repository implements ledger-service data access (pgx).
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/ledger-service/internal/models"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrDuplicate  = errors.New("duplicate")
	ErrUnbalanced = errors.New("unbalanced")
)

type LedgerRepository interface {
	// CreateJournal inserts a journal + entries in ONE tx; DB trigger asserts balance.
	CreateJournal(ctx context.Context, j *models.JournalEntry) error
	GetJournal(ctx context.Context, journalID string) (*models.JournalEntry, error)
	GetByTransactionID(ctx context.Context, transactionID string) (*models.JournalEntry, error)
	// GetBalance computes the ledger balance for an account (source of truth for reconciliation).
	GetBalance(ctx context.Context, accountID string) (string, string, error)
	GetTransactions(ctx context.Context, accountID string, limit, offset int) ([]*models.JournalEntry, error)
}

type ledgerRepository struct {
	db     *pgxpool.Pool
	logger *logger.Logger
}

func NewLedgerRepository(db *pgxpool.Pool, log *logger.Logger) LedgerRepository {
	return &ledgerRepository{db: db, logger: log}
}

func (r *ledgerRepository) CreateJournal(ctx context.Context, j *models.JournalEntry) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Idempotency on transaction_id (ADR-007): unique constraint backstop; app-level check first.
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM journal_entries WHERE transaction_id=$1)`,
		j.TransactionID).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return ErrDuplicate
	}

	if err := tx.QueryRow(ctx, `
		INSERT INTO journal_entries (journal_id, transaction_id, transaction_type, description, metadata)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING posted_at`,
		j.JournalID, j.TransactionID, j.TransactionType, j.Description, j.Metadata,
	).Scan(&j.PostedAt); err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicate
		}
		return fmt.Errorf("insert journal: %w", err)
	}

	for i := range j.Entries {
		e := &j.Entries[i]
		if err := tx.QueryRow(ctx, `
			INSERT INTO ledger_entries (entry_id, journal_id, account_id, entry_type, amount, currency)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING created_at`,
			e.EntryID, j.JournalID, e.AccountID, e.EntryType, e.Amount, e.Currency,
		).Scan(&e.CreatedAt); err != nil {
			return fmt.Errorf("insert ledger entry: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}
	r.logger.InfoContext("Journal posted", map[string]interface{}{
		"journalId": j.JournalID, "transactionId": j.TransactionID, "entries": len(j.Entries),
	})
	return nil
}

func (r *ledgerRepository) GetJournal(ctx context.Context, journalID string) (*models.JournalEntry, error) {
	return r.loadJournal(ctx, `WHERE j.journal_id = $1`, journalID)
}

func (r *ledgerRepository) GetByTransactionID(ctx context.Context, transactionID string) (*models.JournalEntry, error) {
	return r.loadJournal(ctx, `WHERE j.transaction_id = $1`, transactionID)
}

func (r *ledgerRepository) loadJournal(ctx context.Context, where string, arg string) (*models.JournalEntry, error) {
	row := r.db.QueryRow(ctx, `
		SELECT j.journal_id, j.transaction_id, j.transaction_type, j.description, j.metadata, j.posted_at
		FROM journal_entries j `+where, arg)
	var j models.JournalEntry
	var description *string
	var metadata []byte
	if err := row.Scan(&j.JournalID, &j.TransactionID, &j.TransactionType, &description, &metadata, &j.PostedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if description != nil {
		j.Description = *description
	}
	if metadata != nil {
		if err := json.Unmarshal(metadata, &j.Metadata); err != nil {
			return nil, fmt.Errorf("decode metadata: %w", err)
		}
	}

	rows, err := r.db.Query(ctx, `
		SELECT entry_id, journal_id, account_id, entry_type, amount, currency, created_at
		FROM ledger_entries WHERE journal_id = $1 ORDER BY created_at`, j.JournalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var e models.LedgerEntry
		if err := rows.Scan(&e.EntryID, &e.JournalID, &e.AccountID, &e.EntryType, &e.Amount, &e.Currency, &e.CreatedAt); err != nil {
			return nil, err
		}
		j.Entries = append(j.Entries, e)
	}
	return &j, rows.Err()
}

func (r *ledgerRepository) GetBalance(ctx context.Context, accountID string) (string, string, error) {
	var balance, currency string
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(CASE WHEN entry_type='CREDIT' THEN amount ELSE -amount END), 0)::text,
		       COALESCE(MAX(currency), 'IDR')
		FROM ledger_entries WHERE account_id = $1`, accountID).Scan(&balance, &currency)
	if err != nil {
		return "", "", err
	}
	return balance, currency, nil
}

func (r *ledgerRepository) GetTransactions(ctx context.Context, accountID string, limit, offset int) ([]*models.JournalEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT j.journal_id, j.transaction_id, j.transaction_type, j.description, j.metadata, j.posted_at
		FROM journal_entries j
		JOIN ledger_entries e ON e.journal_id = j.journal_id
		WHERE e.account_id = $1
		ORDER BY j.posted_at DESC
		LIMIT $2 OFFSET $3`, accountID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*models.JournalEntry
	for rows.Next() {
		var j models.JournalEntry
		if err := rows.Scan(&j.JournalID, &j.TransactionID, &j.TransactionType, &j.Description, &j.Metadata, &j.PostedAt); err != nil {
			return nil, err
		}
		out = append(out, &j)
	}
	return out, rows.Err()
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
