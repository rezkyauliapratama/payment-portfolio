// Package client implements HTTP clients for downstream services.
package client

import (
	"context"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// AccountClient talks to account-service.
type AccountClient struct {
	rc *resty.Client
}

type HoldResult struct {
	HoldID string `json:"holdId"`
}

type BalanceResult struct {
	AvailableBalance string `json:"availableBalance"`
	HoldBalance      string `json:"holdBalance"`
}

func NewAccountClient(baseURL string, timeout time.Duration) *AccountClient {
	return &AccountClient{rc: resty.New().SetBaseURL(baseURL).SetTimeout(timeout)}
}

// CreateHold reserves funds; returns hold id.
func (c *AccountClient) CreateHold(ctx context.Context, accountID, amount, referenceID string) (*HoldResult, error) {
	var out HoldResult
	resp, err := c.rc.R().SetContext(ctx).SetResult(&out).SetBody(map[string]any{
		"amount":      amount,
		"referenceId": referenceID,
	}).Post(fmt.Sprintf("/api/v1/accounts/%s/hold", accountID))
	if err != nil {
		return nil, err
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("account hold failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return &out, nil
}

// Debit debits account and releases the hold atomically.
func (c *AccountClient) Debit(ctx context.Context, accountID, amount, holdID, txnID string) error {
	resp, err := c.rc.R().SetContext(ctx).SetBody(map[string]any{
		"amount":        amount,
		"holdId":        holdID,
		"transactionId": txnID,
	}).Post(fmt.Sprintf("/api/v1/accounts/%s/debit", accountID))
	if err != nil {
		return err
	}
	if !resp.IsSuccess() {
		return fmt.Errorf("account debit failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return nil
}

// ReleaseHold releases a hold without debit (compensation).
func (c *AccountClient) ReleaseHold(ctx context.Context, accountID, holdID string) error {
	resp, err := c.rc.R().SetContext(ctx).Delete(fmt.Sprintf("/api/v1/accounts/%s/hold/%s", accountID, holdID))
	if err != nil {
		return err
	}
	if !resp.IsSuccess() {
		return fmt.Errorf("account release hold failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return nil
}

// Credit adds funds back (rollback compensation).
func (c *AccountClient) Credit(ctx context.Context, accountID, amount, txnID string) error {
	resp, err := c.rc.R().SetContext(ctx).SetBody(map[string]any{
		"amount":        amount,
		"transactionId": txnID,
	}).Post(fmt.Sprintf("/api/v1/accounts/%s/credit", accountID))
	if err != nil {
		return err
	}
	if !resp.IsSuccess() {
		return fmt.Errorf("account credit failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return nil
}
