// Package dto defines fee-service request/response types.
package dto

const (
	ErrInvalid = "FEE-E400"
)

// CalculateRequest computes the fee for a transaction.
type CalculateRequest struct {
	TransactionType     string `json:"transactionType" validate:"required,oneof=INTER_BANK INTRA_BANK"`
	Amount              string `json:"amount" validate:"required"`
	Currency            string `json:"currency" validate:"required"`
	DestinationBankCode string `json:"destinationBankCode"`
}

// CalculateResponse is the fee calculation result.
type CalculateResponse struct {
	BaseFee         string   `json:"baseFee"`
	AdditionalFees  []string `json:"additionalFees"`
	TotalFee        string   `json:"totalFee"`
	Currency        string   `json:"currency"`
}
