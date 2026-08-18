// Package client implements HTTP clients for downstream services.
package client

import (
	"context"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// BiFastClient talks to the Mock BI-FAST rail simulator.
type BiFastClient struct {
	rc *resty.Client
}

type RailTransferRequest struct {
	ReferenceID         string
	IdempotencyKey      string
	SourceBankCode      string
	SourceAccountNumber string
	DestBankCode        string
	DestAccountNumber   string
	Amount              string
	Currency            string
	Description         string
}

type RailTransferResult struct {
	TransactionID string `json:"transactionId"`
	Status        string `json:"status"`
	ResponseCode  string `json:"responseCode"`
}

type RailStatusResult struct {
	TransactionID string `json:"transactionId"`
	Status        string `json:"status"`
	ResponseCode  string `json:"responseCode"`
}

func NewBiFastClient(baseURL string, timeout time.Duration) *BiFastClient {
	return &BiFastClient{rc: resty.New().SetBaseURL(baseURL).SetTimeout(timeout)}
}

// Transfer initiates a rail transfer (async: returns PENDING, completes 1-2s later).
func (c *BiFastClient) Transfer(ctx context.Context, req *RailTransferRequest) (*RailTransferResult, error) {
	var out RailTransferResult
	resp, err := c.rc.R().SetContext(ctx).SetResult(&out).SetHeader("Idempotency-Key", req.IdempotencyKey).SetBody(map[string]any{
		"referenceId":         req.ReferenceID,
		"idempotencyKey":      req.IdempotencyKey,
		"sourceBankCode":      req.SourceBankCode,
		"sourceAccountNumber": req.SourceAccountNumber,
		"destBankCode":        req.DestBankCode,
		"destAccountNumber":   req.DestAccountNumber,
		"amount":              req.Amount,
		"currency":            req.Currency,
		"description":         req.Description,
	}).Post("/api/v1/bifast/transfer")
	if err != nil {
		return nil, err
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("rail transfer failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return &out, nil
}

// Status polls the rail for the async outcome.
func (c *BiFastClient) Status(ctx context.Context, transactionID string) (*RailStatusResult, error) {
	var out RailStatusResult
	resp, err := c.rc.R().SetContext(ctx).SetResult(&out).Get(fmt.Sprintf("/api/v1/bifast/transactions/%s", transactionID))
	if err != nil {
		return nil, err
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("rail status failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return &out, nil
}
