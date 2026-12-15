---
name: frontend-design
description: "Design Next.js TypeScript UI for AION with accessibility and privacy."
---

# frontend-design

Read AGENTS.md first.

## Workflow
1. Use typed API contracts, EN/RU i18n and responsive accessible UI.
2. Keep BFF/presentation separate from domain; no direct DB access.
3. Disable public caching of private responses; escape archive text.
4. Test loading/error/empty states, keyboard use and sensitive export preview.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
