# ADR-0010: Incremental delivery and verification

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
Archive + migration first, continuous sync early; full unit/integration/E2E/security/contract/architecture/benchmarks as slices arrive.

## Consequences
Foundation CI validates only present files. No fake feature completion or performance results.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
