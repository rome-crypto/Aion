# ADR-0004: Go + Python and REST/gRPC

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
Go domain services and CLI, Python ML, Next.js TS UI/BFF. External REST behind NGINX, internal gRPC Protobuf with deadlines and auth.

## Consequences
Polyglot build/testing; pin dependencies per service. No cross-language shared domain package.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
