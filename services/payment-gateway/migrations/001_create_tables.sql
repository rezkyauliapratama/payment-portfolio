-- Payment Gateway schema (M1)
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE transfers (
  transfer_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  idempotency_key VARCHAR(100) NOT NULL UNIQUE,
  source_account_id UUID NOT NULL,
  destination_account_number VARCHAR(20) NOT NULL,
  destination_bank_code VARCHAR(8) NOT NULL,
  amount DECIMAL(20,2) NOT NULL,
  fee DECIMAL(20,2) NOT NULL DEFAULT 0,
  currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
  description VARCHAR(200),
  status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
  fraud_assessment_id VARCHAR(100),
  bifast_transaction_id VARCHAR(100),
  hold_id VARCHAR(100),
  error_code VARCHAR(20),
  error_message TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  completed_at TIMESTAMPTZ
);

CREATE INDEX idx_transfers_status ON transfers(status);
CREATE INDEX idx_transfers_source ON transfers(source_account_id);
