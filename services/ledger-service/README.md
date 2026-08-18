# Ledger Service

Immutable, append-only system of record for every money movement (Era 1, M1). The ledger-computed balance is the reconciliation source of truth against Account Service.

## Endpoints

| Method | Path | Description |
|---|---|---|
| POST | /api/v1/journal-entries | Post balanced journal (idempotent on transactionId) |
| GET | /api/v1/journal-entries/:id | Get journal + entries |
| POST | /api/v1/journal-entries/:id/reversal | Post REVERSAL journal (compensation) |
| GET | /api/v1/accounts/:id/balance | Ledger-computed balance |
| GET | /api/v1/accounts/:id/transactions | Paginated history |
| GET | /health, /ready | Probes |

## Integrity

- DB trigger `assert_journal_balanced()` rejects any journal where Σdebit ≠ Σcredit (LED-E422)
- Append-only: DB role has no UPDATE/DELETE grants on `ledger_entries`; corrections are always a new REVERSAL journal
- Idempotent on `transaction_id` (ADR-007): duplicate post returns the stored journal

## Error codes

LED-E400 invalid · LED-E404 not found · LED-E409 duplicate · LED-E422 unbalanced
