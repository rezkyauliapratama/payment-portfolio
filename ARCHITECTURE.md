# Architecture — Payment Portfolio

> Condensed from the full blueprint (Notion, v2.0.0, 2 Jul 2026). This file is the repo's single source of truth for architecture. Full details (build-ready specs, DDL, error taxonomy) live in the Notion blueprint and per-service READMEs.

## 1. Core concept

Two eras, built incrementally:

- **Era 1 — Reliable Core (no AI):** Accounts, double-entry ledger, payment orchestration, external rail integration (BI-FAST mock), notifications. In-repo proofs: idempotency, compensation, append-only ledger via database grants, structured logs. Reliability and observability harnesses live in the ai-reliability-lab overlay (ADR-008).
- **Era 2 — Intelligence Layer:** Fraud detection in three increments: deterministic rules → ML anomaly scoring → LLM-generated explanations (AWS Bedrock). **LLM explains; it never decides.**

Each milestone is independently demo-able — if later milestones slip, earlier ones still stand as portfolio evidence. Weekly capacity capped at ≤12h (hard rule P0).

## 2. Services

| Service | Status | Era | Role |
|---|---|---|---|
| Mock Rail | ✅ Built (M0, GAP-01 fixed) | E1 | External rail simulator; deliberately does not move internal balances |
| Notification | ✅ Built (M0, GAP-02 fixed) | E1 | EMAIL/SMS/PUSH dispatch, channel-tagged |
| Account | ✅ M1 | E1 | Source of truth for balances and short-lived holds (TTL 300s) |
| Ledger | ✅ M1 | E1 | Append-only double-entry system of record |
| Fee | ✅ M1 (stub) | E1 | Fee calculation (flat 2500 IDR inter-bank at M1) |
| Payment Gateway | ✅ M1 | E1 | Orchestrates one transfer; owns compensation |
| Fraud Detection | 🆕 M3→M4→M5 | E2 | APPROVE/REVIEW/DENY + (M5) LLM explanation |

## 3. Transfer flow (target, end state)

```
Client → Payment Gateway
  1. Idempotency check (gateway-level)
  2. Fraud assess  ──→ Fraud Detection  [M3+; APPROVE/REVIEW/DENY]
  3. Place hold    ──→ Account Service
  4. Calculate fee ──→ Fee Service
  5. Rail transfer ──→ Mock Rail     [timeout only; retry/breaker moved to lab overlay, ADR-008]
  6. Debit + release hold ──→ Account Service   (on rail success)
  7. Post journal  ──→ Ledger Service   (double-entry: debit source, credit dest/settlement)
  8. Notify (async)──→ Notification
  Compensation: any failure after step 3 → release hold; after step 6 → reversal journal.
```

At M1 the flow is steps 1, 3–8 (no fraud). Fraud is inserted at step 2 in M3 without changing anything downstream — that is the proof of clean layering.

## 4. Dependency matrix

- Synchronous (REST): Gateway → Account, Ledger, Fee, Fraud (M3+), Mock Rail.
- Asynchronous: Gateway → Notification (fire-and-forget); Fraud → Notification (FRAUD_ALERT, M3+).

## 5. Conventions

- Go + Fiber, pgx, one Postgres DB per service, shared libs (`logger`, `middleware`, `uuid`).
- Package layout: `cmd/api/main.go` + `internal/{handler,service,repository,dto,models,client,config,middleware}`.
- Amounts: string on the wire, `decimal.Decimal` in logic, `DECIMAL(20,2)` at rest (ADR-005).
- Every service exposes `/health` and `/ready`.

## 6. Data architecture (key schemas)

- **Account:** `accounts(account_id, customer_id, account_number UNIQUE, account_type, currency, available_balance, hold_balance, status, version, timestamps)`; `account_holds(hold_id, account_id, amount, reference_id UNIQUE, expires_at, released, created_at)` + partial index on active holds.
- **Ledger:** `journal_entries(journal_id, transaction_id UNIQUE, transaction_type, description, posted_at, metadata JSONB)`; `ledger_entries(entry_id, journal_id FK, account_id, entry_type DEBIT|CREDIT, amount > 0, currency, balance_after, created_at)`. Trigger: per-journal Σdebit = Σcredit else reject. Append-only — no UPDATE/DELETE grants.
- **Gateway:** `transfers(transfer_id, idempotency_key UNIQUE, source_account_id, destination_*, amount, fee, status PENDING|PROCESSING|REVIEW|COMPLETED|FAILED|COMPENSATED, fraud_assessment_id, rail_transaction_id, error_code, error_message, timestamps)`.
- **Fraud:** `fraud_rules(rule_id, signal, points, enabled)`; `fraud_assessments(assessment_id, transaction_id, account_id, rule_score, ml_score, decision, signals JSONB, explanation, latency_ms, assessed_at)`; `fraud_feedback(assessment_id, reviewer_decision, notes, decided_at)`.

## 7. AI / Fraud strategy (Era 2)

- **Layer 1 — Deterministic rules (M3):** fast (<80ms), explainable, zero deps. Score 0–100: ≥90 DENY, 60–89 REVIEW, <60 APPROVE. Data-driven (`fraud_rules` table), not hardcoded.
- **Layer 2 — ML anomaly score (M4):** Isolation Forest over synthetic features (amount z-score vs 30-day history, hour/day-of-week, new-destination flag, velocity windows). Served in-process (ONNX) or sidecar; returns probability 0–1 **alongside** the rule score (ADR-004).
- **Layer 3 — LLM explanation via Bedrock (M5):** async, post-decision, never on the critical path. Guardrails: LLM must not invent signals not in input; validation that output references only supplied facts. Bedrock down → decision unaffected, template fallback.
- **Feedback loop (stretch):** reviewer overrides → `fraud_feedback` = future retraining set.

## 8. Milestones & decision gates

| Milestone | Deadline | Key deliverables |
|---|---|---|
| M0 Foundation | 15 Aug 2026 | ✅ Done — repo/docs, GAP-01 + GAP-02 fixes, root compose, CI, OpenAPI |
| M1 Core Money Movement | 30 Sep 2026 | ✅ Built — Account, Ledger, Fee stub, Gateway; transfer end-to-end + compensation |
| M2 Observability | moved to ai-reliability-lab overlay (ADR-008) | Correlation ID, Prometheus/Grafana, circuit breaker, SLOs, load test measured externally |
| M3 Rules Fraud | Oct 2026 | Fraud service rules, REVIEW parking, review-decision endpoint |
| M4 ML Scoring | Oct 2026 | Isolation Forest, dual signals, divergence → auto-REVIEW |
| M5 LLM Explainability | Oct–Nov 2026 | Bedrock explanations, cost/latency logging, outage demo |
| Post-M5 Showcase | 30 Nov 2026 | Demo video, live deploy, README GIFs, LinkedIn/CV link |

Gates: Sep 30 (M0+M1 + Article 1?) · Nov 30 (showcase-ready?). Never cut the demo video.

## 9. Deployment strategy

- **Local/demo:** single `docker compose up` — the primary reviewer experience.
- **Live deploy (OKR 1.7):** one small VM (2 vCPU/4GB, ≤ ~$20/mo) running compose or k3s; Caddy TLS; Bedrock is the only managed dependency.
- **Honest performance section:** publish measured TPS/latency from ai-reliability-lab overlay load tests (ADR-008); note "how this scales" (HPA, read replicas, ClickHouse) as design discussion, not built infra.
- Kubernetes manifests: optional stretch after M5.

## 10. Gap register (from M0 code review)

| Gap | Severity | Status |
|---|---|---|
| GAP-01: BI-FAST idempotency check not wired | HIGH | ✅ Fixed in M0 (replay + code 45) |
| GAP-02: No FRAUD_ALERT notification channel | LOW | ✅ Fixed in M0 |
| GAP-03..GAP-10 | — | M2+ scope (correlation ID, metrics, resilience) moved to ai-reliability-lab overlay per ADR-008; see Notion blueprint §2.4 |

## 11. Architecture Decision Records

See [docs/adr/](docs/adr/) — ADR-001 through ADR-008 (indexed in README).
