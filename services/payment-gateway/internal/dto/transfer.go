// Package dto defines payment-gateway request/response types.
package dto

const (
	ErrInvalid    = "GW-E400"
	ErrFraudDeny  = "GW-E402"
	ErrNotFound   = "GW-E404"
	ErrInsufficient = "GW-E409"
	ErrRailDown   = "GW-E503"
)

// TransferStatus mirrors the transfers state machine.
type TransferStatus string

const (
	StatusPending     TransferStatus = "PENDING"
	StatusProcessing  TransferStatus = "PROCESSING"
	StatusCompleted   TransferStatus = "COMPLETED"
	StatusFailed      TransferStatus = "FAILED"
	StatusCompensated TransferStatus = "COMPENSATED"
)

// CreateTransferRequest is the POST /transfers body.
type CreateTransferRequest struct {
	SourceAccountID          string `json:"sourceAccountId" validate:"required"`
	DestinationAccountNumber string `json:"destinationAccountNumber" validate:"required"`
	DestinationAccountName   string `json:"destinationAccountName"`
	DestinationBankCode      string `json:"destinationBankCode" validate:"required"`
	Amount                   string `json:"amount" validate:"required"`
	Currency                 string `json:"currency"`
	Description              string `json:"description"`
	// SourceAccountNumber / SourceBankCode feed the rail (Mock BI-FAST).
	// Defaults: CENAIDJA + SourceAccountID when omitted (demo mode).
	SourceAccountNumber string `json:"sourceAccountNumber"`
	SourceBankCode      string `json:"sourceBankCode"`
}

// TransferResponse is returned on POST /transfers and GET /transfers/:id.
type TransferResponse struct {
	TransferID          string `json:"transferId"`
	Status              string `json:"status"`
	SourceAccountID     string `json:"sourceAccountId"`
	DestinationAccount  string `json:"destinationAccountNumber"`
	DestinationBankCode string `json:"destinationBankCode"`
	Amount              string `json:"amount"`
	Fee                 string `json:"fee,omitempty"`
	Currency            string `json:"currency"`
	Description         string `json:"description,omitempty"`
	FraudAssessmentID   string `json:"fraudAssessmentId,omitempty"`
	BiFastTransactionID string `json:"bifastTransactionId,omitempty"`
	ErrorCode           string `json:"errorCode,omitempty"`
	ErrorMessage        string `json:"errorMessage,omitempty"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
	CompletedAt         string `json:"completedAt,omitempty"`
}
