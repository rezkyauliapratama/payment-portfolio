// Package client implements HTTP clients for downstream services.
package client

import (
	"context"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// LedgerClient talks to ledger-service.
type LedgerClient struct {
	rc *resty.Client
}

type JournalEntryInput struct {
	AccountID string
	EntryType string // DEBIT | CREDIT
	Amount    string
	Currency  string
}

func NewLedgerClient(baseURL string, timeout time.Duration) *LedgerClient {
	return &LedgerClient{rc: resty.New().SetBaseURL(baseURL).SetTimeout(timeout)}
}

// PostJournal posts a balanced journal; returns journalId.
func (c *LedgerClient) PostJournal(ctx context.Context, txnID, txnType, description string, entries []JournalEntryInput) (string, error) {
	body := map[string]any{
		"transactionId":   txnID,
		"transactionType": txnType,
		"description":     description,
		"entries":         entries,
	}
	var out struct {
		JournalID string `json:"journalId"`
	}
	resp, err := c.rc.R().SetContext(ctx).SetResult(&out).SetBody(body).Post("/api/v1/journal-entries")
	if err != nil {
		return "", err
	}
	if !resp.IsSuccess() {
		return "", fmt.Errorf("ledger post journal failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return out.JournalID, nil
}

// Reversal posts a REVERSAL journal for the given journal id.
func (c *LedgerClient) Reversal(ctx context.Context, journalID, reversalTxnID string) error {
	resp, err := c.rc.R().SetContext(ctx).SetBody(map[string]any{
		"reversalTransactionId": reversalTxnID,
	}).Post(fmt.Sprintf("/api/v1/journal-entries/%s/reversal", journalID))
	if err != nil {
		return err
	}
	if !resp.IsSuccess() {
		return fmt.Errorf("ledger reversal failed: %d %s", resp.StatusCode(), resp.Body())
	}
	return nil
}
