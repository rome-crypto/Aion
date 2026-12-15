---
name: architecture-review
description: "Review service boundaries, dependencies and architecture changes."
---

# architecture-review

Read AGENTS.md first.

## Workflow
1. Map inbound/outbound adapters and domain/application dependencies.
2. Check ownership, contract versioning, failure boundaries and cost of additional services.
3. Review ADRs 0001–0007; reject cross-schema SQL and shared business objects.
4. Return evidence, severity, remedies and verification tests.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
