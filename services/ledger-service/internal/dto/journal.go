// Package dto defines ledger-service request/response types.
package dto

const (
	ErrInvalid      = "LED-E400"
	ErrNotFound     = "LED-E404"
	ErrDuplicate    = "LED-E409"
	ErrUnbalanced   = "LED-E422"
)

// JournalEntryRequest posts a balanced journal (idempotent on transactionId).
type JournalEntryRequest struct {
	TransactionID   string        `json:"transactionId" validate:"required"`
	TransactionType string        `json:"transactionType" validate:"required"`
	Description     string        `json:"description"`
	Entries         []EntryInput  `json:"entries" validate:"required"`
}

type EntryInput struct {
	AccountID string `json:"accountId" validate:"required"`
	EntryType string `json:"entryType" validate:"required,oneof=DEBIT CREDIT"`
	Amount    string `json:"amount" validate:"required"`
	Currency  string `json:"currency" validate:"required"`
}

// JournalEntryResponse is returned on create/read.
type JournalEntryResponse struct {
	JournalID       string                `json:"journalId"`
	TransactionID   string                `json:"transactionId"`
	TransactionType string                `json:"transactionType"`
	Description     string                `json:"description"`
	PostedAt        string                `json:"postedAt"`
	Entries         []LedgerEntryResponse `json:"entries"`
}

type LedgerEntryResponse struct {
	EntryID   string `json:"entryId"`
	JournalID string `json:"journalId"`
	AccountID string `json:"accountId"`
	EntryType string `json:"entryType"`
	Amount    string `json:"amount"`
	Currency  string `json:"currency"`
}

// BalanceResponse is the ledger-computed balance for an account.
type BalanceResponse struct {
	AccountID string `json:"accountId"`
	Balance   string `json:"balance"`
	Currency  string `json:"currency"`
}
