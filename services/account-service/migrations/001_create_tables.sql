-- Account Service schema (M1)
-- One database per service; money is DECIMAL(20,2) (ADR-005).

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE accounts (
  account_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  customer_id UUID NOT NULL,
  account_number VARCHAR(20) UNIQUE NOT NULL,
  account_type VARCHAR(20) NOT NULL,
  currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
  available_balance DECIMAL(20,2) NOT NULL DEFAULT 0 CHECK (available_balance >= 0),
  hold_balance      DECIMAL(20,2) NOT NULL DEFAULT 0 CHECK (hold_balance >= 0),
  status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
  version INT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE account_holds (
  hold_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  account_id UUID NOT NULL REFERENCES accounts(account_id),
  amount DECIMAL(20,2) NOT NULL CHECK (amount > 0),
  reference_id VARCHAR(100) NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  released BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_holds_active ON account_holds(account_id)
  WHERE NOT released AND expires_at > NOW();

CREATE INDEX idx_holds_reference ON account_holds(reference_id);
