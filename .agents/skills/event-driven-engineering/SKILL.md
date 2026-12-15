---
name: event-driven-engineering
description: "Implement Kafka domain events and RabbitMQ work queues."
---

# event-driven-engineering

Read AGENTS.md first.

## Workflow
1. Classify fact events vs job commands; do not duplicate semantics.
2. Persist transactional outbox; ACK after durable commit; deduplicate inbox.
3. Use aggregate sequencing, correlation, schema versions, DLQ and bounded retries.
4. Minimize retained PII; test duplicate, reordered, replayed and lost acknowledgments.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
