-- WP1 deterministic demo cast for the Account Service.
-- Fixed UUIDs and balances so every reset reproduces the same world.
-- Account numbers mirror the Mock Rail participant list under CENAIDJA
-- (the fixture bank the gateway sends as source bank code), so demo
-- transfers validate end-to-end against the rail seed.
-- Balances and statuses are the demo contract; timestamps use NOW() by design
-- (determinism covers identifiers, numbers, and money, not wall clock).

INSERT INTO accounts (
  account_id, customer_id, account_number, account_type, currency,
  available_balance, hold_balance, status, version
) VALUES
-- Primary demo customer account (rail: CENAIDJA 1122334455).
('acc00001-0000-4000-8000-000000000001',
 'c0c00001-0000-4000-8000-000000000001',
 '1122334455', 'savings', 'IDR', 25000000.00, 0.00, 'ACTIVE', 1),
-- Business account for larger demo transfers (rail: CENAIDJA 9988776655).
('acc00001-0000-4000-8000-000000000002',
 'c0c00001-0000-4000-8000-000000000002',
 '9988776655', 'current', 'IDR', 150000000.00, 0.00, 'ACTIVE', 1);
