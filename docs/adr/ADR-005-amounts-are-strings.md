# ADR-005 — Amounts are strings end-to-end

- **Status:** Accepted
- **Date:** 2026-07-02 (blueprint v2.0), enforced in Mock BI-FAST

## Context
Float64 for money causes precision bugs. v1.0 flagged this as a BLOCKER; it was fixed in the existing Mock BI-FAST code and must be mandatory everywhere.

## Decision
Money is represented as: JSON string on the wire → `decimal.Decimal` (shopspring/decimal) in Go logic → `DECIMAL(20,2)` in Postgres. Custom `UnmarshalJSON` coerces legacy numeric input; validation enforces max 2 dp, positive, ≤10B cap.

## Consequences
- No float precision surprises in balances, holds, fees, or journals.
- Uniform rule across all services (existing and new).
