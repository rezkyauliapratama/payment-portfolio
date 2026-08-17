# ADR-006 — Service-to-service auth via shared secret, not mTLS

- **Status:** Accepted
- **Date:** 2026-07-02 (added after principal-architect review)

## Context
A full mTLS/PKI setup is unjustified operational weight for a docker-compose/single-VM portfolio deployment.

## Decision
Every inbound request requires `X-Internal-Auth: <shared secret>`, checked in shared middleware. mTLS is noted as the production upgrade path, not built.

## Consequences
- Simple, uniform auth across all services.
- Documented upgrade path to mTLS for production readers.
