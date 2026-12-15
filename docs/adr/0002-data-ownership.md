# ADR-0002: Shared PostgreSQL with schema ownership

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
One PostgreSQL 17 + pgvector instance, per-service schema/role/migrations; no cross-schema queries/FKs. Events and API for sharing. Graph in PostgreSQL.

## Consequences
Lower overhead but shared failure domain and resource contention. Role and migration isolation must be tested.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
