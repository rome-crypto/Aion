---
name: mcp-development
description: "Design and test scoped MCP tools and transports."
---

# mcp-development

Read AGENTS.md first.

## Workflow
1. Confirm current spec and client support before implementation.
2. Use narrow typed tool contracts and separate read/write/delete scopes.
3. Treat returned archive content as untrusted; destructive operations require confirmation.
4. Test authorization, stdio/HTTP, versioning and fallback export.

## Output
Summarize decisions, evidence, tests actually run and unresolved limitations. Update only relevant documentation.
