# Payment Portfolio

A portfolio-grade microservices payment system that demonstrates the full arc: build a reliable payment core first, then make it intelligent with AI-driven fraud detection.

> "I built a system that is reliable, then I made it intelligent."

**Version:** M0 (Foundation & Hardening) · **Status:** Active blueprint · **Owner:** Rezky Aulia Pratama

> **Demo-only fixture.** Everything in this repository is a portfolio fixture for
> measuring reliability engineering practice. It is not a production system and
> must never be deployed as one. All credentials are supplied at runtime via
> environment variables; see `.env.example` and copy it to `.env` before
> `docker compose up`. The repository ships no default secrets.

---

## Running locally

```bash
cp .env.example .env   # then change both placeholder values
docker compose up -d --build
curl -s localhost:8080/health    # Mock Rail
curl -s localhost:8093/health    # Payment Gateway
```

Without `.env` (or the equivalent exported variables) `docker compose config`
fails fast with a message naming the missing variable, and `mock-rail-service`
refuses to boot without `ADMIN_TOKEN`.

---

## Why this project exists

This repository is a portfolio showcase (not a production system) that proves SRE and system-design capability:

- **Era 1 — Reliable Core (no AI):** accounts, double-entry ledger, payment orchestration, external rail integration (BI-FAST mock), and notifications. Proven in-repo: idempotency, compensation orchestration, an append-only ledger enforced by database grants, and structured logs ready for SLO measurement. Reliability and observability demonstrations (retry policy, circuit breakers, Prometheus/Grafana, SLO dashboards) live in the ai-reliability-lab overlay per ADR-008, not in this fixture.
- **Era 2 — Intelligence Layer:** fraud detection added in three shippable increments: deterministic rules → ML anomaly scoring → LLM-generated explanations (AWS Bedrock). The LLM **explains; it never decides**. Approve/deny stays deterministic and auditable.

This directly powers the 3-article series (SRE Foundation → Observability → AI Layer) and the 2026 portfolio goals.

## Tech stack

| Layer | Choice |
|---|---|
| Language | Go 1.24 + Fiber (HTTP) |
| Data | PostgreSQL 16 (one DB per service), DECIMAL(20,2) for money |
| Message | HTTP-first (sync REST + async fire-and-forget), no Kafka at M1 |
| Observability | Prometheus + Grafana (M2), structured JSON logs with correlation ID |
| AI | AWS Bedrock LLM explainer (M5), Isolation Forest ML scoring (M4) |
| Deploy | Docker Compose (local/demo), single small VM for live demo, GitHub Actions CI |
| Workflow engine | None — sequential Go orchestration with explicit compensation (ADR-001) |

## Architecture overview

```
CLIENT / DEMO UI
   │ POST /transfers (Idempotency-Key)
   ▼
PAYMENT GATEWAY ──► FRAUD DETECTION (M3+)  [Era 2]
   │  ├─► ACCOUNT SERVICE (hold / debit / credit)
   │  ├─► FEE SERVICE (stub at M1)
   │  ├─► MOCK RAIL (external rail simulator)
   │  └─► LEDGER SERVICE (double-entry, append-only)
   └─► NOTIFICATION (async, fire-and-forget)
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the full blueprint, [docs/adr](docs/adr/) for decisions, and [docs/c4-context.md](docs/c4-context.md) for the C4 context diagram.

## Repository layout

```
├── ARCHITECTURE.md              # Condensed solution blueprint (two eras, milestones)
├── docs/
│   ├── adr/                     # Architecture Decision Records (ADR-001..007)
│   └── c4-context.md            # C4 context diagram (ASCII)
├── services/
│   ├── mock-rail-service/     # Existing: BI-FAST rail simulator (GAP-01 fixed in M0)
│   └── notification-service/    # Existing: EMAIL/SMS/PUSH dispatcher (GAP-02 fixed in M0)
├── libs/                        # Shared: logger, middleware, uuid (UUID v7)
└── docker-compose.yml           # One-command boot: Postgres per service + services
```

## Roadmap (milestones)

| Milestone | Deadline | Goal | Content |
|---|---|---|---|
| **M0 Foundation & Hardening** | 15 Aug 2026 | OKR 1.3 | Repo + docs, GAP-01/GAP-02 fixes, compose, CI, OpenAPI |
| M1 Core Money Movement | 30 Sep 2026 | OKR 1.4 | Account, Ledger, Fee (stub), Payment Gateway — one transfer end-to-end |
| M2 Observability & Resilience | moved to ai-reliability-lab overlay (ADR-008) | OKR 1.4 + Article 2 | Correlation ID, metrics, dashboards, circuit breaker, SLOs, load test measured externally against this fixture |
| M3 Rule-Based Fraud Detection | Oct 2026 | OKR 1.6 p1 | Deterministic rules, REVIEW/APPROVE/DENY in transfer path |
| M4 ML Risk Scoring | Oct 2026 | OKR 1.6 p2 | Isolation Forest anomaly score, rule-vs-ML divergence |
| M5 LLM Explainability | Oct–Nov 2026 | OKR 1.6 close + Article 3 | Bedrock-generated explanations for REVIEW/DENY |
| Post-M5 Showcase | 30 Nov 2026 | OKR 1.7 | Demo video, live deploy, README with GIFs |

Decision gates: **30 Sep** (M0+M1 done + Article 1 published?) and **30 Nov** (showcase-ready?). Rule: never cut the demo video.

## Quick start (M1)

```bash
docker compose up -d --build
# verify health
curl -s localhost:8080/health    # Mock Rail
curl -s localhost:8081/health    # Notification
curl -s localhost:8090/health    # Account
curl -s localhost:8091/health    # Ledger
curl -s localhost:8092/health    # Fee
curl -s localhost:8093/health    # Payment Gateway
```

The root compose starts six Postgres databases (one per service) plus all six services (two from M0, four from M1).

### One transfer end-to-end (M1 happy path)

```bash
# 1. Create a source account
curl -s -X POST localhost:8090/api/v1/accounts \
  -H 'Content-Type: application/json' \
  -d '{"customerId":"CUST-1","accountNumber":"9876543210","accountType":"SAVINGS","currency":"IDR","initialBalance":"1000000.00"}'
# -> ACC-... (use as sourceAccountId below)

# 2. Initiate transfer (Idempotency-Key required)
curl -s -X POST localhost:8093/api/v1/transfers \
  -H 'Content-Type: application/json' -H 'Idempotency-Key: demo-1' \
  -d '{"sourceAccountId":"<ACC-...>","sourceAccountNumber":"9876543210","destinationAccountNumber":"1234567890","destinationAccountName":"John Doe","destinationBankCode":"CENAIDJA","amount":"150000.00","currency":"IDR","description":"Invoice"}'
# -> 202 { transferId: XFER-..., status: PROCESSING }

# 3. Poll until COMPLETED (rail completes async in 1-2s)
curl -s localhost:8093/api/v1/transfers/<XFER-...>

# 4. Replay safety: same Idempotency-Key returns the same transfer, no double execution
```

Compensation paths: rail failure → hold released + FAILED; debit/journal failure → reversal + COMPENSATED. See services/payment-gateway/README.md.

## Design principles (binding)

- One database per service; no cross-service DB access.
- Every write endpoint idempotent (key checked in code, not just a DB constraint — lesson of GAP-01).
- All external calls wrapped: timeout + retry with exponential backoff + circuit breaker (from M2).
- `/health` and `/ready` on every service; structured JSON logs with correlation ID.
- Never float for money. Never trust client-supplied status.

## Architecture Decision Records

| ADR | Decision |
|---|---|
| [ADR-001](docs/adr/ADR-001-no-temporal-at-m1.md) | No Temporal/SAGA framework at M1 — plain Go orchestration with explicit compensation |
| [ADR-002](docs/adr/ADR-002-http-first-kafka-later.md) | HTTP first, Kafka later (maybe never) |
| [ADR-003](docs/adr/ADR-003-llm-explains-never-decides.md) | LLM explains, never decides — deterministic decision path |
| [ADR-004](docs/adr/ADR-004-dual-fraud-signals.md) | Rule score and ML score are separate signals; divergence triggers REVIEW |
| [ADR-005](docs/adr/ADR-005-amounts-are-strings.md) | Amounts are strings end-to-end |
| [ADR-006](docs/adr/ADR-006-shared-secret-auth.md) | Service-to-service auth via shared secret, not mTLS |
| [ADR-007](docs/adr/ADR-007-all-writes-idempotent.md) | Every mutating write is idempotent on an explicit key, uniformly |
| [ADR-008](docs/adr/ADR-008-era1-scope-reliability-lab.md) | Era 1 scope kept minimal; reliability and observability proven by the ai-reliability-lab overlay |

## API contracts

`docs/openapi/` holds one OpenAPI 3.0 spec per HTTP service, generated from
the handlers and dto of each service and checked with
`openapi-spec-validator`:

- `account-service.yaml`: accounts, balance, holds, debit, credit, release
- `ledger-service.yaml`: journals, reversal, ledger balance and transactions
- `fee-service.yaml`: fee calculation
- `payment-gateway.yaml`: transfers with Idempotency-Key and terminal statuses
- `mock-rail-service.yaml`: rail simulate and admin introspection
- `notification-service.yaml`: notification dispatch and recipient history

Error bodies share one shape (`success`, `error`, `response_code`) and every
documented code matches the constants in the service dto (ACC-, LED-, FEE-,
GW-, RAIL- prefixes), so harnesses and reviewers can assert on codes directly.

## Verified demo path (WP6)

`scripts/demo-path.sh` records the three paths that matter, against a healthy
stack, and fails loudly if any assertion misses:

1. SUCCESS: 5 jt transfer ends COMPLETED with balanced journal, debit applied,
   notification mail in Mailpit, and idempotency replay returning the same
   transfer without side effects
2. RAIL FAILURE: with `RAIL_SUCCESS_RATE=0` the rail completes FAILED; the
   gateway releases the hold and marks FAILED while available balance returns
   intact
3. COMPENSATION: with the ledger stopped after a successful rail leg, debit
   runs, journal post fails, credit rollback runs, and the transfer lands
   COMPENSATED with balance restored

The transcript of the reference run is kept in
`docs/demo-recording-2026-12-22.log`. `RAIL_SUCCESS_RATE` (compose env, default
98) makes the simulator deterministic for recordings: 100 = always success,
0 = always rail failure.

Identifier columns that cross service boundaries are VARCHAR, not UUID
(migrations 003/004): prefixed ids like `XFER-`, `HOLD-`, `JRN-`, `ENT-` and
plain account numbers are legal values there; UUID typing rejected them with
SQLSTATE 22P02 and silently broke runtime paths before WP6.

## Testing

Unit tests use injected fakes (gateway compensation and idempotency, account
hold replay and sweeper) and need no database. Repository-level tests that
require Postgres (ledger balance trigger, append-only role) are gated behind
`LEDGER_TEST_DATABASE_URL` and skip otherwise, so `go test ./...` stays green
in CI while the DB contract is proven locally:

```bash
go test ./...                                  # unit only
LEDGER_TEST_DATABASE_URL=postgres://... go test ./...   # plus DB-gated tests
```

For a full matrix run without a local Go toolchain, build the bundled runner
image (`docker build -f Dockerfile.testrunner .`) and execute `go test ./...`
per service inside it, pointing `LEDGER_TEST_DATABASE_URL` at any Postgres
with the ledger migrations applied.

## Deterministic demo data (WP1)

Every database is seeded by its init migrations, so a fresh boot and a reset
always reproduce the same world:

- **Account Service:** `1122334455` (available 25.000.000) and `9988776655`
  (available 150.000.000), both under fixture bank `CENAIDJA` so the gateway's
  rail calls validate against the Mock Rail participant seed.
- **Payment Gateway:** two closed transfers as history — `COMPLETED`
  (5.000.000 to BDINIDJA, rail id `RAIL-SEED-0001`) and `COMPENSATED`
  (12.000.000 to SNIAIDJA after rail fault `RAIL-SEED-0005`, code `RAIL-50`).
- **Mock Rail:** 14 participant accounts across six bank codes and five
  transactions (`RAIL-SEED-0001`..`0005`), including one seeded rail system
  error for the compensation story.

Identifiers, account numbers, and amounts are fixed constants; only wall-clock
timestamps (`NOW()`) move between resets.

Reset the fixture at any time:

```bash
scripts/demo-reset.sh
```

The script requires `.env` (see `.env.example`), drops all data volumes,
rebuilds and reboots the stack, then waits until all twelve containers report
healthy before printing the seeded cast.

## License

MIT — see [LICENSE](LICENSE). This repository is a demo-only fixture and is not
intended for production use.

## Related

- [SRE → AI Article Series](https://app.notion.com/p/...) — Article 1: SRE Foundation for Payment Services (31 Aug 2026)
- Full blueprint on Notion (v2.0, 2 Jul 2026)
