# ADR-0006: Local authentication and privacy

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
Local identity, server-side sessions, scoped hashed integration tokens, per-service authz, private default. Local ML; explicit consent for cloud. Archive untrusted.

## Consequences
Design threat model; no public ingress before audit, encryption/retention and derivative deletion required.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
