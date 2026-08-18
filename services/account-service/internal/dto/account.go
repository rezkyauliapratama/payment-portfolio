// Package dto defines account-service request/response types.
package dto

// Account codes (ADR-005: amounts are strings on the wire).
const (
	ErrInvalidRequest      = "ACC-E400"
	ErrInsufficientBalance = "ACC-E402"
	ErrAccountNotFound     = "ACC-E404"
	ErrDuplicateAccount    = "ACC-E409"
	ErrDuplicateHoldRef    = "ACC-E410"
	ErrHoldMissing         = "ACC-E411"
	ErrDebitMismatch       = "ACC-E412"
	ErrOptimisticLock      = "ACC-E409C"
)

// CreateAccountRequest creates a new account.
type CreateAccountRequest struct {
	CustomerID     string `json:"customerId" validate:"required"`
	AccountNumber  string `json:"accountNumber" validate:"required"`
	AccountType    string `json:"accountType" validate:"required"`
	Currency       string `json:"currency"`
	InitialBalance string `json:"initialBalance"`
}

// AccountResponse is returned on create/balance reads.
type AccountResponse struct {
	AccountID        string `json:"accountId"`
	AccountNumber    string `json:"accountNumber"`
	AccountType      string `json:"accountType"`
	Currency         string `json:"currency"`
	AvailableBalance string `json:"availableBalance"`
	HoldBalance      string `json:"holdBalance"`
	Status           string `json:"status"`
	Version          int    `json:"version"`
}

// CreateHoldRequest reserves funds (default TTL from config).
type CreateHoldRequest struct {
	Amount        string `json:"amount" validate:"required"`
	ReferenceID   string `json:"referenceId" validate:"required"`
	ExpirySeconds *int   `json:"expirySeconds"`
}

// HoldResponse is returned when a hold is created.
type HoldResponse struct {
	HoldID      string `json:"holdId"`
	AccountID   string `json:"accountId"`
	Amount      string `json:"amount"`
	ExpiresAt   string `json:"expiresAt"`
}

// DebitRequest debits an account and releases a hold atomically.
type DebitRequest struct {
	Amount        string `json:"amount" validate:"required"`
	TransactionID string `json:"transactionId" validate:"required"`
	HoldID        string `json:"holdId" validate:"required"`
	Description   string `json:"description"`
}

// CreditRequest credits an account.
type CreditRequest struct {
	Amount        string `json:"amount" validate:"required"`
	TransactionID string `json:"transactionId" validate:"required"`
	Description   string `json:"description"`
}
