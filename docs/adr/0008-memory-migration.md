# ADR-0008: Portable, versioned memory

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
L0–L4, evidence, candidate review, recorded and valid time, export manifests and mobile/manual fallback; no hidden APIs.

## Consequences
Native mobile sync cannot be promised; deletion and retention trump archival completeness.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
