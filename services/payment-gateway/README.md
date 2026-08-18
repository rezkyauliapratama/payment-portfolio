# Payment Gateway

Orchestrates one transfer end-to-end across all services; the only service that owns the multi-step workflow and its compensation (Era 1, M1, ADR-001).

## Flow

```
POST /transfers (Idempotency-Key)
  1. idempotency check (replay on hit)
  2. Account.Hold        -> on error: FAILED
  3. Fee.Calculate
  4. BiFast.Transfer     -> initiate + poll rail (COMPLETED/FAILED)
  5. Account.Debit       -> releases hold atomically
  6. Ledger.PostJournal  -> double-entry (debit source, credit destination)
  7. Notification (async, non-fatal)
Compensation: rail failure -> release hold + FAILED
             debit/journal failure -> release hold / reversal + credit rollback + COMPENSATED
```

## Endpoints

| Method | Path | Description |
|---|---|---|
| POST | /api/v1/transfers | Initiate transfer (Idempotency-Key required; 202 PROCESSING, replay 200) |
| GET | /api/v1/transfers/:id | Full transfer record |
| GET | /health, /ready | Probes |

## State machine

PENDING → PROCESSING → COMPLETED | FAILED | COMPENSATED (REVIEW added M3+)

## Error codes

GW-E400 invalid · GW-E404 not found · GW-E409 downstream insufficient funds · GW-E503 rail unavailable · GW-E500 internal

## Downstream URLs (env)

ACCOUNT_SERVICE_URL · LEDGER_SERVICE_URL · FEE_SERVICE_URL · BIFAST_SERVICE_URL · NOTIFICATION_SERVICE_URL
