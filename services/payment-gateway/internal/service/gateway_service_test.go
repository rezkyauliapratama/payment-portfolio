package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/client"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/models"
	"github.com/rezkyauliapratama/payment-portfolio/services/payment-gateway/internal/repository"
)

// ---------- fakes ----------

type fakeRepo struct {
	mu        sync.Mutex
	byKey     map[string]*models.Transfer
	byID      map[string]*models.Transfer
	statuses  map[string]string
	errCodes  map[string]string
	createErr error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		byKey:    map[string]*models.Transfer{},
		byID:     map[string]*models.Transfer{},
		statuses: map[string]string{},
		errCodes: map[string]string{},
	}
}

func (f *fakeRepo) Create(ctx context.Context, t *models.Transfer) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createErr != nil {
		return f.createErr
	}
	if _, dup := f.byKey[t.IdempotencyKey]; dup {
		return repository.ErrDuplicate
	}
	f.byKey[t.IdempotencyKey] = t
	f.byID[t.TransferID] = t
	f.statuses[t.TransferID] = t.Status
	return nil
}

func (f *fakeRepo) GetByIdempotencyKey(ctx context.Context, key string) (*models.Transfer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.byKey[key]; ok {
		return t, nil
	}
	return nil, repository.ErrNotFound
}

func (f *fakeRepo) GetByID(ctx context.Context, id string) (*models.Transfer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.byID[id]; ok {
		cp := *t
		if st, sok := f.statuses[id]; sok {
			cp.Status = st
		}
		if ec, eok := f.errCodes[id]; eok {
			cp.ErrorCode = ec
		}
		return &cp, nil
	}
	return nil, repository.ErrNotFound
}

func (f *fakeRepo) UpdateStatus(ctx context.Context, id, status, errCode, errMsg string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.statuses[id] = status
	f.errCodes[id] = errCode
	return nil
}

func (f *fakeRepo) UpdateAfterRail(ctx context.Context, id, status, railTxnID, holdID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.statuses[id] = status
	if t, ok := f.byID[id]; ok {
		t.RailTransactionID = railTxnID
		t.HoldID = holdID
	}
	return nil
}

func (f *fakeRepo) UpdateCompleted(ctx context.Context, id, status, fee string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.statuses[id] = status
	return nil
}

type fakeAccount struct {
	mu           sync.Mutex
	holdCalls    int
	holdErr      error
	debitErr     error
	releaseCalls []string
	creditCalls  []string
}

func (a *fakeAccount) CreateHold(ctx context.Context, accountID, amount, referenceID string) (*client.HoldResult, error) {
	a.mu.Lock()
	a.holdCalls++
	a.mu.Unlock()
	if a.holdErr != nil {
		return nil, a.holdErr
	}
	return &client.HoldResult{HoldID: "HOLD-1"}, nil
}

func (a *fakeAccount) Debit(ctx context.Context, accountID, amount, holdID, txnID string) error {
	return a.debitErr
}

func (a *fakeAccount) ReleaseHold(ctx context.Context, accountID, holdID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.releaseCalls = append(a.releaseCalls, holdID)
	return nil
}

func (a *fakeAccount) Credit(ctx context.Context, accountID, amount, txnID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.creditCalls = append(a.creditCalls, txnID)
	return nil
}

type fakeFee struct{}

func (fakeFee) Calculate(ctx context.Context, txnType, amount, currency, destBank string) (*client.FeeResult, error) {
	return &client.FeeResult{TotalFee: "2500.00"}, nil
}

type fakeLedger struct {
	mu           sync.Mutex
	postJournalID string
	postErr      error
	reversalCalls []string
}

func (l *fakeLedger) PostJournal(ctx context.Context, txnID, txnType, description string, entries []client.JournalEntryInput) (string, error) {
	if l.postErr != nil {
		return l.postJournalID, l.postErr
	}
	return "JRN-1", nil
}

func (l *fakeLedger) Reversal(ctx context.Context, journalID, reversalTxnID string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.reversalCalls = append(l.reversalCalls, journalID)
	return nil
}

type fakeRail struct {
	status string
	err    error
}

func (r *fakeRail) Transfer(ctx context.Context, req *client.RailTransferRequest) (*client.RailTransferResult, error) {
	if r.err != nil {
		return nil, r.err
	}
	return &client.RailTransferResult{TransactionID: "RAIL-1"}, nil
}

func (r *fakeRail) Status(ctx context.Context, transactionID string) (*client.RailStatusResult, error) {
	return &client.RailStatusResult{Status: r.status}, nil
}

type fakeNotify struct{}

func (fakeNotify) SendTransferNotification(ctx context.Context, recipientID, message string) error {
	return nil
}

// ---------- helpers ----------

func testLogger(t *testing.T) *logger.Logger {
	t.Helper()
	logger.Initialize(logger.Config{LogLevel: "silent", Output: io.Discard, ServiceName: "gateway-test"})
	return logger.Get()
}

func testConfig() *config.Config {
	return &config.Config{
		RailTimeout:   120 * time.Millisecond,
		RailPollEvery: 15 * time.Millisecond,
	}
}

func newRequest() *dto.CreateTransferRequest {
	return &dto.CreateTransferRequest{
		SourceAccountID:        "acc-1",
		SourceAccountNumber:    "1122334455",
		SourceBankCode:         "CENAIDJA",
		DestinationAccountNumber: "9876543210",
		DestinationBankCode:    "BDINIDJA",
		Amount:                 "5000000.00",
		Currency:               "IDR",
	}
}

// ---------- tests ----------

// Compensation: debit failure must release the hold and mark COMPENSATED.
func TestCompensationReleasesHoldOnDebitFailure(t *testing.T) {
	repo := newFakeRepo()
	acc := &fakeAccount{debitErr: errors.New("boom")}
	svc := NewGatewayService(repo, testConfig(), testLogger(t), acc, &fakeLedger{}, fakeFee{}, &fakeRail{status: "COMPLETED"}, fakeNotify{})

	resp, err := svc.CreateTransfer(context.Background(), "KEY-DEBIT-FAIL", newRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != string(dto.StatusCompensated) {
		t.Fatalf("status = %q, want COMPENSATED", resp.Status)
	}
	if len(acc.releaseCalls) != 1 || acc.releaseCalls[0] != "HOLD-1" {
		t.Fatalf("ReleaseHold calls = %v, want exactly [HOLD-1]", acc.releaseCalls)
	}
}

// Compensation: journal post failure must trigger ledger Reversal plus credit
// rollback, then mark COMPENSATED.
func TestCompensationReversesJournalOnPostFailure(t *testing.T) {
	repo := newFakeRepo()
	acc := &fakeAccount{}
	led := &fakeLedger{postJournalID: "JRN-42", postErr: errors.New("ledger down")}
	svc := NewGatewayService(repo, testConfig(), testLogger(t), acc, led, fakeFee{}, &fakeRail{status: "COMPLETED"}, fakeNotify{})

	resp, err := svc.CreateTransfer(context.Background(), "KEY-JRN-FAIL", newRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != string(dto.StatusCompensated) {
		t.Fatalf("status = %q, want COMPENSATED", resp.Status)
	}
	if len(led.reversalCalls) != 1 || led.reversalCalls[0] != "JRN-42" {
		t.Fatalf("Reversal calls = %v, want exactly [JRN-42]", led.reversalCalls)
	}
	if len(acc.creditCalls) != 1 || !strings.HasSuffix(acc.creditCalls[0], "-ROLLBACK") {
		t.Fatalf("Credit rollback calls = %v, want one *-ROLLBACK", acc.creditCalls)
	}
	if len(acc.releaseCalls) != 0 {
		t.Fatalf("hold must not be released on journal-failure path (debit already moved funds), got %v", acc.releaseCalls)
	}
}

// Idempotency: a replayed key returns the stored transfer and never touches
// account or rail.
func TestIdempotencyReplaySkipsOrchestration(t *testing.T) {
	repo := newFakeRepo()
	stored := &models.Transfer{
		TransferID: "XFER-STORED", IdempotencyKey: "KEY-REPLAY",
		SourceAccountID: "acc-1", DestinationAccount: "9876543210",
		DestinationBankCode: "BDINIDJA", Amount: "1000.00", Currency: "IDR",
		Status: "COMPLETED", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	repo.byKey["KEY-REPLAY"] = stored
	repo.byID["XFER-STORED"] = stored
	acc := &fakeAccount{}
	rail := &fakeRail{status: "COMPLETED"}
	svc := NewGatewayService(repo, testConfig(), testLogger(t), acc, &fakeLedger{}, fakeFee{}, rail, fakeNotify{})

	resp, err := svc.CreateTransfer(context.Background(), "KEY-REPLAY", newRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TransferID != "XFER-STORED" {
		t.Fatalf("transferID = %q, want XFER-STORED", resp.TransferID)
	}
	acc.mu.Lock()
	holds := acc.holdCalls
	acc.mu.Unlock()
	if holds != 0 || len(acc.releaseCalls) != 0 || len(acc.creditCalls) != 0 {
		t.Fatalf("account client must not be called on replay (holds=%d release=%v credit=%v)", holds, acc.releaseCalls, acc.creditCalls)
	}
}

// Rail FAILED: hold released and transfer FAILED (not compensated).
func TestRailFailureReleasesHoldAndFails(t *testing.T) {
	repo := newFakeRepo()
	acc := &fakeAccount{}
	svc := NewGatewayService(repo, testConfig(), testLogger(t), acc, &fakeLedger{}, fakeFee{}, &fakeRail{status: "FAILED"}, fakeNotify{})

	resp, err := svc.CreateTransfer(context.Background(), "KEY-RAIL-FAIL", newRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != string(dto.StatusFailed) {
		t.Fatalf("status = %q, want FAILED", resp.Status)
	}
	if len(acc.releaseCalls) != 1 {
		t.Fatalf("ReleaseHold calls = %v, want exactly one", acc.releaseCalls)
	}
}

// Rail polling timeout: yields FAILED after releasing the hold.
func TestRailPollTimeoutReleasesHold(t *testing.T) {
	repo := newFakeRepo()
	acc := &fakeAccount{}
	svc := NewGatewayService(repo, testConfig(), testLogger(t), acc, &fakeLedger{}, fakeFee{}, &fakeRail{status: "PROCESSING"}, fakeNotify{})

	resp, err := svc.CreateTransfer(context.Background(), "KEY-RAIL-TIMEOUT", newRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != string(dto.StatusFailed) {
		t.Fatalf("status = %q, want FAILED", resp.Status)
	}
	if resp.ErrorCode != dto.ErrRailDown {
		t.Fatalf("errorCode = %q, want %q", resp.ErrorCode, dto.ErrRailDown)
	}
	if len(acc.releaseCalls) != 1 {
		t.Fatalf("ReleaseHold calls = %v, want exactly one", acc.releaseCalls)
	}
}
