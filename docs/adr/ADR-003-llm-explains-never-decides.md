# ADR-003 — LLM explains, never decides

- **Status:** Accepted
- **Date:** 2026-07-02 (blueprint v2.0)

## Context
Era 2 adds an LLM (AWS Bedrock) to the payment path. Financial decisioning must remain deterministic, testable, fast, and auditable. A probabilistic model producing approve/deny directly would violate that.

## Decision
Approve/deny is always produced by deterministic rules (M3) + optionally an ML score threshold (M4). The Bedrock call generates human-readable justification for REVIEW-queue items and audit trails. The LLM never sits on the decision critical path.

## Consequences
- Decision path stays <100ms and fully testable.
- LLM failure (Bedrock down) does not affect decisions — template fallback explanation.
- Safer pattern for financial systems and a stronger portfolio talking point.
