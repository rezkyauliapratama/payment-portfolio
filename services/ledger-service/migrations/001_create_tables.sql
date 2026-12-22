-- Ledger Service schema (M1)
-- Append-only: DB role has NO UPDATE/DELETE grants on ledger_entries.
-- Balance assertion: per-journal sum of signed amounts must be zero.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE journal_entries (
  journal_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  transaction_id VARCHAR(100) NOT NULL UNIQUE,
  transaction_type VARCHAR(50) NOT NULL,
  description TEXT,
  metadata JSONB,
  posted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE ledger_entries (
  entry_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  journal_id UUID NOT NULL REFERENCES journal_entries(journal_id),
  account_id UUID NOT NULL,
  entry_type VARCHAR(10) NOT NULL CHECK (entry_type IN ('DEBIT','CREDIT')),
  amount DECIMAL(20,2) NOT NULL CHECK (amount > 0),
  currency VARCHAR(3) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_journal ON ledger_entries(journal_id);
CREATE INDEX idx_ledger_account ON ledger_entries(account_id);

-- Balance assertion: sum of signed amounts per journal must be zero.
CREATE OR REPLACE FUNCTION assert_journal_balanced() RETURNS TRIGGER AS $$
BEGIN
  IF (SELECT COALESCE(SUM(CASE WHEN entry_type='DEBIT' THEN amount ELSE -amount END),0)
      FROM ledger_entries WHERE journal_id = NEW.journal_id) <> 0 THEN
    RAISE EXCEPTION 'LED-E422 journal % does not balance', NEW.journal_id;
  END IF;
  RETURN NEW;
END; $$ LANGUAGE plpgsql;

-- Balance assertion runs at COMMIT: an immediate row trigger would reject
-- the first (still unbalanced) leg of every journal before the second lands.
CREATE CONSTRAINT TRIGGER trg_assert_journal_balanced
  AFTER INSERT ON ledger_entries
  DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION assert_journal_balanced();
