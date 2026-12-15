# ADR-0007: Compose first, Kubernetes later

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
Docker Compose profiles for optional brokers/monitoring; OpenTelemetry + Prometheus + Grafana. Kubernetes after actual load/restore/sizing tests.

## Consequences
Single-node is not HA. Pin images/digests before release; no deployment from foundation without owner review.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
