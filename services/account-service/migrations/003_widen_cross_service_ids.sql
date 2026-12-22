-- WP6: customer_id is caller-supplied free string; UUID typing rejected
-- non-hex customer identifiers at account creation.
ALTER TABLE accounts
  ALTER COLUMN customer_id TYPE VARCHAR(64);
