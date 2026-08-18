// Package models defines payment-gateway domain models.
package models

import "time"

// Transfer is one payment orchestration record.
type Transfer struct {
	TransferID          string
	IdempotencyKey      string
	SourceAccountID     string
	DestinationAccount  string
	DestinationBankCode string
	Amount              string
	Fee                 string
	Currency            string
	Description         string
	Status              string
	FraudAssessmentID   string
	BiFastTransactionID string
	HoldID              string
	ErrorCode           string
	ErrorMessage        string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	CompletedAt         *time.Time
}
