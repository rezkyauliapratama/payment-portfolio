// Package models defines account-service domain models.
package models

import "time"

// Account is the source of truth for balance and holds.
type Account struct {
	AccountID        string    `json:"accountId" db:"account_id"`
	CustomerID       string    `json:"customerId" db:"customer_id"`
	AccountNumber    string    `json:"accountNumber" db:"account_number"`
	AccountType      string    `json:"accountType" db:"account_type"`
	Currency         string    `json:"currency" db:"currency"`
	AvailableBalance string    `json:"availableBalance" db:"available_balance"`
	HoldBalance      string    `json:"holdBalance" db:"hold_balance"`
	Status           string    `json:"status" db:"status"`
	Version          int       `json:"version" db:"version"`
	CreatedAt        time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time `json:"updatedAt" db:"updated_at"`
}

// Hold reserves funds on an account for a limited time.
type Hold struct {
	HoldID      string    `json:"holdId" db:"hold_id"`
	AccountID   string    `json:"accountId" db:"account_id"`
	Amount      string    `json:"amount" db:"amount"`
	ReferenceID string    `json:"referenceId" db:"reference_id"`
	ExpiresAt   time.Time `json:"expiresAt" db:"expires_at"`
	Released    bool      `json:"released" db:"released"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}
