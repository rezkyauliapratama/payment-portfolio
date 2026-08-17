# C4 Context Diagram — Payment Portfolio

> Context level (C4 model): the system boundary, external actors, and the external dependency. Era tags: [E1] reliable core, [E2] intelligence layer. Milestone tags: (Mx).

```
                          ┌─────────────────────────────┐
                          │   RECRUITER / DEMO VIEWER   │
                          │  (or demo UI / curl client) │
                          └──────────────┬──────────────┘
                                         │ HTTPS
                                         ▼
┌────────────────────────────────────────────────────────────────────────────┐
│                      PAYMENT PORTFOLIO  (system)                          │
│                                                                           │
│  ┌───────────────────────────────┐                                        │
│  │   Payment Gateway (M1) [E1]   │   orchestrates one transfer, owns      │
│  │   idempotency . orchestration │   compensation (ADR-001)               │
│  └──┬────┬────┬────┬────┬────┬───┘                                        │
│     │    │    │    │    │    │                                            │
│     ▼    ▼    ▼    ▼    ▼    └──► Notification (exists) [E1]              │
│  Fraud Account Fee Mock          (async, channel-tagged)                  │
│  (M3+) (M1) (M1) BI-FAST                                                  │
│  [E2]  [E1] [E1] (exists)  ──►  Ledger (M1) [E1]  append-only, double-entry│
│        [E1]                   └► (posts journal after debit)              │
│                                                                           │
│  every service owns its own PostgreSQL database                            │
└──────┬────────────────────────────────────────────────────────────────────┘
       │
       │ async, post-decision (M5)
       ▼
┌─────────────────┐
│  AWS BEDROCK    │  external: LLM explainer (Era 2, M5)
│  LLM explainer  │  explains REVIEW/DENY; never decides (ADR-003)
└─────────────────┘
```

## External actors & dependencies

| Actor / Dependency | Type | Interaction |
|---|---|---|
| Recruiter / demo viewer | Human | Reviews README, runs `docker compose up`, watches demo video (OKR 1.7) |
| Mock BI-FAST | Internal service | Simulates the external BI-FAST rail; intentional source of latency/failure for M2 resilience demos |
| AWS Bedrock | External (M5) | LLM explanation generation; pay-per-call, logged; failure does not affect decision path |

## Boundary notes

- No customer-facing auth/session at M1 — trusted upstream caller gated by `X-Internal-Auth` shared secret (ADR-006).
- No workflow engine, no Kafka at M1 (ADR-001, ADR-002).
- The LLM is strictly outside the decision path: approve/deny is always deterministic (ADR-003, ADR-004).
