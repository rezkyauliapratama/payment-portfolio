package dto

import "testing"

func validRequest() *TransferRequest {
	return &TransferRequest{
		ReferenceID:         "REF-1",
		IdempotencyKey:      "IDEM-1",
		SourceBankCode:      "CENAIDJA",
		SourceAccountNumber: "1122334455",
		DestBankCode:        "BDINIDJA",
		DestAccountNumber:   "9876543210",
		Amount:              "5000000.00",
	}
}

// A complete request validates and defaults currency to IDR.
func TestValidateAcceptsCompleteRequest(t *testing.T) {
	r := validRequest()
	if err := r.Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	if r.Currency != "IDR" {
		t.Fatalf("currency = %q, want default IDR", r.Currency)
	}
}

// Missing and malformed rail identifiers are rejected with clear errors.
func TestValidateRejectsBadIdentifiers(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*TransferRequest)
	}{
		{"missing source bank", func(r *TransferRequest) { r.SourceBankCode = "" }},
		{"short bank code", func(r *TransferRequest) { r.DestBankCode = "BDIN" }},
		{"short source account", func(r *TransferRequest) { r.SourceAccountNumber = "123" }},
		{"missing amount", func(r *TransferRequest) { r.Amount = "" }},
		{"bad amount format", func(r *TransferRequest) { r.Amount = "sepuluh" }},
		{"missing reference", func(r *TransferRequest) { r.ReferenceID = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := validRequest()
			tc.mut(r)
			if err := r.Validate(); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}
