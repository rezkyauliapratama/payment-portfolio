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
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/dto"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/models"
	"github.com/rezkyauliapratama/payment-portfolio/services/account-service/internal/repository"
)

// ---------- fake repository ----------

type fakeRepo struct {
	mu            sync.Mutex
	holds         map[string]*models.Hold
	byReference   map[string]*models.Hold
	createHoldErr error
	expireCalls   int
	expiredIDs    []string
	releaseCalls  int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		holds:       map[string]*models.Hold{},
		byReference: map[string]*models.Hold{},
	}
}

func (f *fakeRepo) Create(ctx context.Context, acc *models.Account) error { return nil }
func (f *fakeRepo) GetByID(ctx context.Context, id string) (*models.Account, error) {
	return &models.Account{AccountID: id, AvailableBalance: "0", Status: "ACTIVE"}, nil
}
func (f *fakeRepo) GetByNumber(ctx context.Context, number string) (*models.Account, error) {
	return nil, repository.ErrNotFound
}
func (f *fakeRepo) UpdateWithVersion(ctx context.Context, acc *models.Account, expectedVersion int) error {
	return nil
}
func (f *fakeRepo) CreateHold(ctx context.Context, accountID string, hold *models.Hold) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createHoldErr != nil {
		return f.createHoldErr
	}
	f.holds[hold.HoldID] = hold
	f.byReference[hold.ReferenceID] = hold
	return nil
}
func (f *fakeRepo) GetHold(ctx context.Context, accountID, holdID string) (*models.Hold, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if h, ok := f.holds[holdID]; ok {
		return h, nil
	}
	return nil, repository.ErrNotFound
}
func (f *fakeRepo) GetHoldByReference(ctx context.Context, accountID, referenceID string) (*models.Hold, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if h, ok := f.byReference[referenceID]; ok {
		return h, nil
	}
	return nil, repository.ErrNotFound
}
func (f *fakeRepo) DebitAndReleaseHold(ctx context.Context, accountID, holdID, amount, txnID, description string) (*models.Account, error) {
	return nil, errors.New("not used in these tests")
}
func (f *fakeRepo) Credit(ctx context.Context, accountID, amount, txnID, description string) (*models.Account, error) {
	return &models.Account{AccountID: accountID, AvailableBalance: amount, Status: "ACTIVE"}, nil
}
func (f *fakeRepo) ReleaseHold(ctx context.Context, accountID, holdID string) (*models.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releaseCalls++
	if _, ok := f.holds[holdID]; !ok {
		return nil, repository.ErrNotFound
	}
	return &models.Account{AccountID: accountID, AvailableBalance: "0", Status: "ACTIVE"}, nil
}
func (f *fakeRepo) ExpireHolds(ctx context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.expireCalls++
	return f.expiredIDs, nil
}

// ---------- helpers ----------

func testLogger(t *testing.T) *logger.Logger {
	t.Helper()
	logger.Initialize(logger.Config{LogLevel: "silent", Output: io.Discard, ServiceName: "account-test"})
	return logger.Get()
}

func testConfig(sweepInterval time.Duration) *config.Config {
	return &config.Config{
		HoldDefaultTTLSeconds: 300,
		HoldSweepInterval:     sweepInterval,
		OptimisticLockRetries: 3,
		DB:                    config.DatabaseConfig{URL: "postgres://unused"},
	}
}

// ---------- tests ----------

// ADR-007: same referenceId replays the stored hold instead of creating a new one.
func TestCreateHoldIdempotentReplayByReference(t *testing.T) {
	repo := newFakeRepo()
	svc := NewAccountService(repo, testConfig(time.Hour), testLogger(t))

	first, err := svc.CreateHold(context.Background(), "acc-1", &dto.CreateHoldRequest{
		ReferenceID: "REF-1", Amount: "100.00",
	})
	if err != nil {
		t.Fatalf("first hold: %v", err)
	}
	second, err := svc.CreateHold(context.Background(), "acc-1", &dto.CreateHoldRequest{
		ReferenceID: "REF-1", Amount: "100.00",
	})
	if err != nil {
		t.Fatalf("replay hold: %v", err)
	}
	if first.HoldID != second.HoldID {
		t.Fatalf("replay returned different hold: %q vs %q", first.HoldID, second.HoldID)
	}
	repo.mu.Lock()
	created := len(repo.holds)
	repo.mu.Unlock()
	if created != 1 {
		t.Fatalf("repo holds = %d, want 1 (replay must not insert)", created)
	}
}

// Insufficient balance maps to the documented ACC error code.
func TestCreateHoldInsufficientBalanceMapsErrorCode(t *testing.T) {
	repo := newFakeRepo()
	repo.createHoldErr = repository.ErrBalance
	svc := NewAccountService(repo, testConfig(time.Hour), testLogger(t))

	_, err := svc.CreateHold(context.Background(), "acc-1", &dto.CreateHoldRequest{
		ReferenceID: "REF-2", Amount: "999999.00",
	})
	if err == nil {
		t.Fatal("expected error for insufficient balance")
	}
	if !strings.Contains(err.Error(), dto.ErrInsufficientBalance) {
		t.Fatalf("error = %q, want containing %q", err.Error(), dto.ErrInsufficientBalance)
	}
}

// Hold sweeper: with a tiny interval the sweeper goroutine must call
// ExpireHolds at least once and log released ids.
func TestHoldSweeperExpiresHolds(t *testing.T) {
	repo := newFakeRepo()
	repo.expiredIDs = []string{"HOLD-EXPIRED-1"}
	svc := NewAccountService(repo, testConfig(20*time.Millisecond), testLogger(t))

	ctx, cancel := context.WithCancel(context.Background())
	svc.StartHoldSweeper(ctx)
	time.Sleep(120 * time.Millisecond)
	cancel()

	repo.mu.Lock()
	calls := repo.expireCalls
	repo.mu.Unlock()
	if calls < 1 {
		t.Fatalf("ExpireHolds calls = %d, want >= 1", calls)
	}
}
