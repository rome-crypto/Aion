# ADR-0003: Kafka events and RabbitMQ jobs

Status: Accepted design (implementation pending)

## Context
Approved AION architecture, 2026-12-16. See SPECIFICATION.md.

## Decision
Kafka for immutable domain event metadata/replay, RabbitMQ for explicit commands/workers. Outbox/inbox, at-least-once, idempotency, ack, bounded retries, DLQ.

## Consequences
Two brokers cost RAM and operational complexity; use opt-in profiles. No redundant publication of work as both event and job, no PII in durable broker logs.

## Verification
Add tests and operational evidence in the implementing slice; revise this ADR explicitly if constraints change.
