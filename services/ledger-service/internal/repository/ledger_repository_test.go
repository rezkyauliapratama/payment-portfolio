package repository

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/libs/uuid"
	"github.com/rezkyauliapratama/payment-portfolio/services/ledger-service/internal/models"
)

// DB-gated integration test (WP4): run against a real Postgres with the
// ledger migrations applied by setting LEDGER_TEST_DATABASE_URL; skipped
// otherwise so `go test ./...` stays green without a database.
func ledgerTestDB(t *testing.T) LedgerRepository {
	t.Helper()
	url := os.Getenv("LEDGER_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("LEDGER_TEST_DATABASE_URL not set; skipping DB-gated ledger test")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("ping: %v", err)
	}
	logger.Initialize(logger.Config{LogLevel: "silent", Output: io.Discard, ServiceName: "ledger-test"})
	return NewLedgerRepository(pool, logger.Get())
}

func journal(txnID string, entries ...models.LedgerEntry) *models.JournalEntry {
	return &models.JournalEntry{
		JournalID:       uuid.Generate(),
		TransactionID:   txnID,
		TransactionType: "TRANSFER",
		Description:     "wp4 test",
		Entries:         entries,
	}
}

func leg(account, typ, amount string) models.LedgerEntry {
	return models.LedgerEntry{EntryID: uuid.Generate(), AccountID: account, EntryType: typ, Amount: amount, Currency: "IDR"}
}

// The balance trigger must accept a balanced journal.
func TestBalancedJournalCommits(t *testing.T) {
	repo := ledgerTestDB(t)
	j := journal("WP4-BAL-1",
		leg("a0000000-0000-4000-8000-000000000001", "DEBIT", "250.00"),
		leg("a0000000-0000-4000-8000-000000000002", "CREDIT", "250.00"),
	)
	if err := repo.CreateJournal(context.Background(), j); err != nil {
		t.Fatalf("balanced journal must commit, got: %v", err)
	}
	got, err := repo.GetJournal(context.Background(), j.JournalID)
	if err != nil {
		t.Fatalf("get journal: %v", err)
	}
	if len(got.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(got.Entries))
	}
}

// The balance trigger must reject an unbalanced journal with LED-E422.
func TestUnbalancedJournalRejected(t *testing.T) {
	repo := ledgerTestDB(t)
	j := journal("WP4-UNBAL-1",
		leg("a0000000-0000-4000-8000-000000000001", "DEBIT", "250.00"),
		leg("a0000000-0000-4000-8000-000000000002", "CREDIT", "240.00"),
	)
	err := repo.CreateJournal(context.Background(), j)
	if err == nil {
		t.Fatal("unbalanced journal must be rejected")
	}
	if !strings.Contains(err.Error(), "LED-E422") {
		t.Fatalf("error = %v, want LED-E422 from balance trigger", err)
	}
}

// ADR-007: replaying the same transaction_id is a duplicate, not a crash.
func TestDuplicateTransactionIdIsIdempotent(t *testing.T) {
	repo := ledgerTestDB(t)
	j := journal("WP4-DUP-1",
		leg("a0000000-0000-4000-8000-000000000001", "DEBIT", "100.00"),
		leg("a0000000-0000-4000-8000-000000000002", "CREDIT", "100.00"),
	)
	if err := repo.CreateJournal(context.Background(), j); err != nil {
		t.Fatalf("first journal: %v", err)
	}
	err := repo.CreateJournal(context.Background(), journal("WP4-DUP-1",
		leg("a0000000-0000-4000-8000-000000000001", "DEBIT", "100.00"),
		leg("a0000000-0000-4000-8000-000000000002", "CREDIT", "100.00"),
	))
	if err != ErrDuplicate {
		t.Fatalf("second journal err = %v, want ErrDuplicate", err)
	}
}
