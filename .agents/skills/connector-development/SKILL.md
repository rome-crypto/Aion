---
name: connector-development
description: "Implement authorized import and incremental source connectors."
---

# connector-development

Read AGENTS.md first.

## Workflow
1. Declare supported capabilities and format versions; avoid hidden APIs/cookies.
2. Validate sizes, ZIP paths, branches, external IDs and versions.
3. Use idempotent writes, checkpoints, offline replay, clear coverage/error reporting.
4. Test partial files, reimports, edits, disconnects and UI changes using synthetic fixtures.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
