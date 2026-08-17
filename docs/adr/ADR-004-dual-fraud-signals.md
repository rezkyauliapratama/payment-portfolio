# ADR-004 — Rule score and ML score are separate signals

- **Status:** Accepted
- **Date:** 2026-07-02 (blueprint v2.0)

## Context
M4 adds an ML anomaly score alongside the deterministic rule score. Blending them into one number hides disagreement and makes review harder.

## Decision
The `/assess` response carries both signals — `ruleScore` and `mlScore` — never a silently blended number. Divergence between them is surfaced, logged, and is itself a review trigger (auto-REVIEW).

## Consequences
- Clearer audit trail: reviewers can see which signal fired and why.
- Divergence becomes a first-class anomaly signal, not a bug.
