---
name: rag-engineering
description: "Design hybrid, temporal and graph retrieval and context selection."
---

# rag-engineering

Read AGENTS.md first.

## Workflow
1. Start with lexical/vector baselines and RRF; apply workspace/ACL before retrieval.
2. Track temporal validity, provenance, graph depth/cycles and model dimensions.
3. Deduplicate and honor token budgets with explicit tokenizer or approximation.
4. Compare recall/nDCG, stale rate, latency and cost; avoid invented results.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
