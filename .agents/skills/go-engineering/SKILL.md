---
name: go-engineering
description: "Implement idiomatic Go services and CLI slices."
---

# go-engineering

Read AGENTS.md first.

## Workflow
1. Use context propagation, errors.Is/As and explicit cancellation/deadlines.
2. Prefer small consumer-owned interfaces, stdlib and typed DTOs; avoid premature abstractions.
3. Keep I/O in adapters; parameterize SQL and scope every request.
4. Run gofmt, go vet, go test and race checks where available; pin dependencies.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
