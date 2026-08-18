// Package client implements HTTP clients for downstream services.
package client

import (
	"context"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// FeeClient talks to fee-service.
type FeeClient struct {
	rc *resty.Client
}

type FeeResult struct {
	TotalFee string `json:"totalFee"`
	Currency string `json:"currency"`
}

func NewFeeClient(baseURL string, timeout time.Duration) *FeeClient {
	return &FeeClient{rc: resty.New().SetBaseURL(baseURL).SetTimeout(timeout)}
}

func (c *FeeClient) Calculate(ctx context.Context, txnType, amount, currency, destBank string) (*FeeResult, error) {
	var out FeeResult
	resp, err := c.rc.R().SetContext(ctx).SetResult(&out).SetBody(map[string]any{
		"transactionType":     txnType,
		"amount":              amount,
		"currency":            currency,
		"destinationBankCode": destBank,
	}).Post("/api/v1/calculate")
	if err != nil {
		return nil, err
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("fee calculate failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return &out, nil
}
