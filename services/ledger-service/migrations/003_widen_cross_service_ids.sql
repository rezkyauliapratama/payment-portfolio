-- WP6: ledger legs reference external account identifiers (source account id
-- and destination account number) supplied by the gateway; UUID typing
-- rejected plain account numbers with SQLSTATE 22P02 and turned every
-- completed rail transfer into a compensated journal failure.
ALTER TABLE ledger_entries
  ALTER COLUMN account_id TYPE VARCHAR(64);
