---
name: benchmarking
description: "Design reproducible information retrieval and performance experiments."
metadata:
  opencode/autoinvoke: false
---

# benchmarking

Read AGENTS.md first.

## Workflow
1. Specify hypotheses, dataset splits, baselines, token budgets, seeds and hardware.
2. Measure precision/recall/MRR/nDCG, stale rate, latency and token/cost metrics.
3. Run ablations and report raw results and limitations.
4. Do not leak personal data or fabricate performance numbers.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
