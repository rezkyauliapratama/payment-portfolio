package service

import (
	"context"
	"testing"

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/dto"
)

func newTestService(t *testing.T) FeeService {
	t.Helper()
	logger.Initialize(logger.Config{LogLevel: "error", IsProduction: false, ServiceName: "fee-service-test"})
	cfg := &config.Config{
		FeeInterBank: "2500.00",
		FeeIntraBank: "0.00",
	}
	return NewFeeService(cfg, logger.Get())
}

func TestCalculateInterBank(t *testing.T) {
	svc := newTestService(t)
	resp, err := svc.Calculate(context.Background(), &dto.CalculateRequest{
		TransactionType: "INTER_BANK",
		Amount:          "150000.00",
		Currency:        "IDR",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TotalFee != "2500.00" {
		t.Errorf("expected 2500.00, got %s", resp.TotalFee)
	}
	if resp.Currency != "IDR" {
		t.Errorf("expected IDR, got %s", resp.Currency)
	}
}

func TestCalculateIntraBank(t *testing.T) {
	svc := newTestService(t)
	resp, err := svc.Calculate(context.Background(), &dto.CalculateRequest{
		TransactionType: "INTRA_BANK",
		Amount:          "100000.00",
		Currency:        "IDR",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TotalFee != "0.00" {
		t.Errorf("expected 0.00, got %s", resp.TotalFee)
	}
}
