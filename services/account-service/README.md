# Account Service

Source of truth for account existence, balance, and short-lived holds (Era 1, M1).

## Endpoints

| Method | Path | Description |
|---|---|---|
| POST | /api/v1/accounts | Create account (409 duplicate) |
| GET | /api/v1/accounts/:id/balance | Balance + version |
| POST | /api/v1/accounts/:id/hold | Reserve funds (default TTL 300s, idempotent on referenceId) |
| POST | /api/v1/accounts/:id/debit | Debit + release hold atomically |
| POST | /api/v1/accounts/:id/credit | Credit funds |
| DELETE | /api/v1/accounts/:id/hold/:holdId | Release hold (compensation, idempotent) |
| GET | /health, /ready | Probes |

## Error codes

ACC-E400 invalid · ACC-E402 insufficient balance · ACC-E404 not found · ACC-E409 duplicate account · ACC-E410 duplicate hold reference · ACC-E411 hold missing/released · ACC-E412 debit/hold mismatch · ACC-E409C optimistic-lock conflict

## Concurrency

Every write is `UPDATE ... WHERE version=$expected` (optimistic lock, bounded retries). Debit + hold-release share one DB transaction. Expired holds are swept by a background ticker (30s).
