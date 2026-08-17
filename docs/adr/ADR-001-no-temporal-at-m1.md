# ADR-001 — No Temporal/SAGA framework at M1

- **Status:** Accepted
- **Date:** 2026-07-02 (blueprint v2.0)

## Context
The M1 money-movement workflow (hold → fee → rail → debit → journal → notify) could be built on a workflow engine like Temporal. v1.0 assumed a SAGA framework would be needed.

## Decision
The M1 workflow is a sequential Go function in the Payment Gateway with explicit compensation branches (deferred hold release, reversal journal). No workflow engine is introduced. Revisit at M2 exit, and only if compensation logic outgrows one function.

## Consequences
- Less framework complexity for a diagram-sized workflow.
- Manual orchestration is better article material (shows the mechanics).
- If Temporal is ever added, it is a labeled increment, not a default.
