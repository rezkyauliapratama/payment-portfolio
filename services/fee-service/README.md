# Fee Service

Decouples fee logic from the Payment Gateway (Era 1, M1 stub-first). Interface is stable; a future `fee_rules` table + Redis cache is additive.

## Endpoint

| Method | Path | Description |
|---|---|---|
| POST | /api/v1/calculate | Calculate fee (INTER_BANK 2500 IDR, INTRA_BANK 0 at M1) |
| GET | /health, /ready | Probes |

## Config

`FEE_INTER_BANK=2500.00` · `FEE_INTRA_BANK=0.00` · `SERVER_PORT=8092`

## Error codes

FEE-E400 invalid · FEE-E500 internal
