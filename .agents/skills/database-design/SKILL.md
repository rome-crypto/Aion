---
name: database-design
description: "Design PostgreSQL schema ownership, migrations and pgvector indexes."
---

# database-design

Read AGENTS.md first.

## Workflow
1. Verify per-service roles, no cross-schema SQL or FKs.
2. Specify uniqueness, transactions, indexes, temporal intervals and deletion paths.
3. Measure query plans and ANN recall; do not confuse FTS with BM25.
4. Test migrations, workspace authorization and duplicate imports.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
