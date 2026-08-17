# ADR-002 — HTTP first, Kafka later (maybe never)

- **Status:** Accepted
- **Date:** 2026-07-02 (blueprint v2.0)

## Context
v1.0 assumed Kafka for async events. For a portfolio-scale system, the async surface is small: notifications (fire-and-forget) and fraud alerts.

## Decision
Use direct HTTP with timeouts + retries for async interactions at M1 (and likely beyond). Kafka is not a default; if a queue is ever added, it is a labeled increment with a measured justification (e.g., notification throughput or durability requirements).

## Consequences
- One less infrastructure dependency; simpler compose file and demo.
- At-least-once semantics via idempotency keys on the receiving side (ADR-007), not via a broker.
