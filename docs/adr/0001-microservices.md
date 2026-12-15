# ADR-0001: Microservices + hexagonal slices

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
Use independently deployable Go/Python services, bounded contexts and inward dependencies. Introduce services incrementally.

## Consequences
More network failures, contracts and operations than a modular monolith; accept for project learning and isolation. No empty services just to match diagram.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
