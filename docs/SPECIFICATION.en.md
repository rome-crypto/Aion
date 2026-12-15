# AION specification — English overview

The detailed canonical requirements are in [SPECIFICATION.md](SPECIFICATION.md), sections 1–42 (Russian). This is an English overview, not a complete line-by-line translation. The approved technology decisions are in [ARCHITECTURE.md](ARCHITECTURE.md) and [ADRs](adr/README.md).

## Product and scope (1–6)
AION is a self-hosted, provider-independent personal AI memory layer. Preserve conversation branches and provenance across multiple accounts, extract verified context, and support migration without a mandatory paid API. Owner control, local-first processing, source capability declarations, idempotent streaming imports, incremental connectors where authorized, and mobile/manual fallback. No hidden APIs or session cookie interception; native mobile history cannot be read automatically without a supported interface.

## Memory and intelligence (7–17)
Five layers: core, semantic, working, episodic, raw archive. Versioned records with evidence, confidence, sensitivity, valid and recorded time, confirmation and lifecycle states. Human review for ambiguous or sensitive facts; never promote model guesses to evidence. Hybrid lexical/vector/temporal/graph retrieval, budgeted context, provenance, bounded traversal and ACLs. Projects and education track verified progress. MCP scoped read/write tools, portable fallback, Python model abstraction with local processing by default.

## Product interfaces (18–21)
Migration bundles in Markdown/JSON/JSONL/TXT/ZIP with instructions, filtered records, manifest and checksums; verify target migration rather than claim restoration. REST /api/v1, CLI, Next.js accessible EN/RU UI (archive, memory, projects, education, context playground, migration and settings).

## Engineering design (22–26)
Go microservices and Python intelligence, Hexagonal/DDD/Vertical Slices; shared PostgreSQL with owned schemas and roles, pgvector/FTS, graph in PostgreSQL. Kafka domain facts, RabbitMQ jobs, transactional outbox and idempotent consumers. REST + gRPC behind NGINX; bounded work, retries, cancellation and explicit job states. Monorepo, typed contracts and independently deployable services introduced incrementally.

## Quality and operations (27–36)
Threat model, local identity, scoped tokens and workspace authorization; no secrets/PII in logs or broker payloads; encrypted backups, restore tests and deletion propagation. Provisional 1M messages/100k memory records, benchmarked latency and resource targets. OTel/Prometheus/Grafana. Unit/integration/E2E/security/architecture/contract tests and benchmark harness, CI and release artifacts. Research baselines compare history, summary, vector, hybrid and temporal/graph approaches. Local computation and bounded budgets; Compose first, Kubernetes later. Full documentation and ADR discipline.

## Delivery (37–42)
Foundation → archive → memory/migration → early sync → retrieval → integrations → web → advanced memory → research/release. MVP acceptance includes repeatable import, provenance, searchable archive, versioned memory, filtered export, deletion, encrypted backup/restore, tests and migration validation. Done requires verified implementation and documentation; no fake completion. MIT; private until first release and explicit owner approval.
