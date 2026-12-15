---
name: security-review
description: "Review trust boundaries, threats, secret exposure and authorization."
metadata:
  opencode/autoinvoke: false
---

# security-review

Read AGENTS.md first.

## Workflow
1. Consult THREAT_MODEL and relevant ADR.
2. Check authz at every boundary, injection/poisoning, SSRF, unsafe files and logs.
3. Do not inspect or transmit real secret values; use canary synthetic tokens.
4. Report severity, evidence, mitigation, residual risk and tests; no production changes.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
