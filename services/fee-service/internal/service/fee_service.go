// Package service implements fee-service business rules (M1 stub).
package service

import (
	"context"

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/fee-service/internal/dto"
)

type FeeService interface {
	Calculate(ctx context.Context, req *dto.CalculateRequest) (*dto.CalculateResponse, error)
}

type feeService struct {
	cfg    *config.Config
	logger *logger.Logger
}

func NewFeeService(cfg *config.Config, log *logger.Logger) FeeService {
	return &feeService{cfg: cfg, logger: log}
}

// Calculate applies the M1 stub rules: flat fee per transaction type.
// Interface is stable; a future fee_rules table + Redis cache is additive.
func (s *feeService) Calculate(ctx context.Context, req *dto.CalculateRequest) (*dto.CalculateResponse, error) {
	baseFee := s.cfg.FeeIntraBank
	if req.TransactionType == "INTER_BANK" {
		baseFee = s.cfg.FeeInterBank
	}

	s.logger.InfoContext("Fee calculated", map[string]interface{}{
		"transactionType": req.TransactionType,
		"amount":          req.Amount,
		"baseFee":         baseFee,
		"currency":        req.Currency,
	})

	return &dto.CalculateResponse{
		BaseFee:        baseFee,
		AdditionalFees: []string{},
		TotalFee:       baseFee,
		Currency:       req.Currency,
	}, nil
}
