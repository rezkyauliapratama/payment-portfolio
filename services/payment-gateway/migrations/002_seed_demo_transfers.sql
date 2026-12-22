-- WP1 deterministic demo history for the Payment Gateway.
-- Two closed transfers so a fresh stack already shows the success path and
-- the compensated failure path in any UI or dataset export. Identifiers,
-- idempotency keys, amounts, and timestamps are fixed constants; the rows are
-- historical display data only (ledger journals for these transfers are not
-- replayed, by design of the fixture).

INSERT INTO transfers (
  transfer_id, idempotency_key, source_account_id, destination_account_number,
  destination_bank_code, amount, fee, currency, description, status,
  rail_transaction_id, error_code, error_message,
  created_at, updated_at, completed_at
) VALUES
-- Success path: 5 juta ke Bank Dinar, fee stub antar-bank.
('fee00001-0000-4000-8000-000000000001',
 'IDEM-SEED-GW-0001',
 'acc00001-0000-4000-8000-000000000001',
 '9876543210', 'BDINIDJA', 5000000.00, 2500.00, 'IDR',
 'Seeded demo: transfer sukses lintas bank',
 'COMPLETED', 'RAIL-SEED-0001', NULL, NULL,
 '2026-08-18 02:00:00+00', '2026-08-18 02:00:05+00', '2026-08-18 02:00:05+00'),
-- Failure path: rail fault lalu compensation, status COMPENSATED.
('fee00001-0000-4000-8000-000000000002',
 'IDEM-SEED-GW-0002',
 'acc00001-0000-4000-8000-000000000001',
 '7777888899', 'SNIAIDJA', 12000000.00, 2500.00, 'IDR',
 'Seeded demo: rail fault, hold dirilis dan transfer dikompensasi',
 'COMPENSATED', 'RAIL-SEED-0005', 'RAIL-50',
 'rail simulated system error; compensation executed',
 '2026-08-18 03:00:00+00', '2026-08-18 03:00:09+00', NULL);
