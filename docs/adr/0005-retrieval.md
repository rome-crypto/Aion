# ADR-0005: Hybrid temporal graph retrieval

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
FTS + pgvector, RRF baseline, temporal filtering, bounded graph expansion, reranking and context budget. Graph owned by Memory; Retrieval owns projections.

## Consequences
Measure quality/latency/ACL and stale rate, no BM25 claim without actual implementation.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
