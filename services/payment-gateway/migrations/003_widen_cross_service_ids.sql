-- WP6: identifiers that cross service boundaries are strings, not UUIDs.
-- transfer_id carries the XFER- prefix and source_account_id carries the
-- account-service identifier supplied by callers; both failed inserts with
-- SQLSTATE 22P02 whenever the value was not hex-uuid shaped, which made the
-- success path impossible at runtime since M1.
ALTER TABLE transfers
  ALTER COLUMN transfer_id TYPE VARCHAR(64),
  ALTER COLUMN source_account_id TYPE VARCHAR(64);
