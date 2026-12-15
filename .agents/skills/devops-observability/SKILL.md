---
name: devops-observability
description: "Configure Compose, CI, metrics, tracing and backup/restore."
---

# devops-observability

Read AGENTS.md first.

## Workflow
1. Keep services private; use opt-in profiles and resource sizing.
2. Validate configs and pin image/dependency versions before release.
3. Use OTel correlation, bounded metric cardinality and redacted logs.
4. Test health, backup and restore, and record actual results.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
