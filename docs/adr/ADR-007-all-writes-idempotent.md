# ADR-007 — Every mutating write is idempotent on an explicit key, uniformly

- **Status:** Accepted
- **Date:** 2026-07-02 (added after principal-architect review)

## Context
GAP-01 exposed that idempotency was enforced only by a DB UNIQUE constraint, producing raw 500s on retry. The fix generalizes the lesson project-wide rather than leaving it as a one-off.

## Decision
Every write endpoint in every service (hold, debit, credit, journal post, assess, transfer) is idempotent on a stated field, checked in application code before the write. Replay returns the stored response; the DB constraint remains as a backstop, not the primary mechanism.

## Consequences
- Retries (client- or gateway-initiated) become safe, normal events.
- Uniform pattern: each spec documents its idempotency key field and replay semantics.
