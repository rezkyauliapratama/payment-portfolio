// Package models defines ledger-service domain models.
package models

import "time"

// JournalEntry is an immutable, balanced set of ledger entries.
type JournalEntry struct {
	JournalID       string         `json:"journalId" db:"journal_id"`
	TransactionID   string         `json:"transactionId" db:"transaction_id"`
	TransactionType string         `json:"transactionType" db:"transaction_type"`
	Description     string         `json:"description" db:"description"`
	Metadata        map[string]any `json:"metadata,omitempty" db:"metadata"`
	PostedAt        time.Time      `json:"postedAt" db:"posted_at"`
	Entries         []LedgerEntry  `json:"entries"`
}

// LedgerEntry is one leg of a journal (DEBIT or CREDIT).
type LedgerEntry struct {
	EntryID    string    `json:"entryId" db:"entry_id"`
	JournalID  string    `json:"journalId" db:"journal_id"`
	AccountID  string    `json:"accountId" db:"account_id"`
	EntryType  string    `json:"entryType" db:"entry_type"`
	Amount     string    `json:"amount" db:"amount"`
	Currency   string    `json:"currency" db:"currency"`
	CreatedAt  time.Time `json:"createdAt" db:"created_at"`
}
