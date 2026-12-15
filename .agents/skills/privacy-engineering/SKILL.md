---
name: privacy-engineering
description: "Design consent, minimization, retention, deletion and backup privacy."
---

# privacy-engineering

Read AGENTS.md first.

## Workflow
1. Map data flow and derived copies including brokers, indexes, caches, exports.
2. Default to local processing, narrow scopes, explicit cloud permission.
3. Define deletion and restore tombstones, backup expiry, evidence and user preview.
4. Do not claim secret filters are perfect; test that deleted data cannot be retrieved.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
