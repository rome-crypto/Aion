# Architecture / approved target

Status: target design, first local archive slice available. See [specification](SPECIFICATION.md) and [ADRs](adr/README.md).

```mermaid
flowchart TD
  C[Web / CLI / browser connector / MCP] --> G[NGINX / REST]
  G --> I[Identity - Go]
  G --> A[Ingestion and Archive - Go]
  G --> M[Memory - Go]
  G --> R[Retrieval and Context - Go]
  G --> X[Integrations and Migration - Go]
  R -->|gRPC| P[Intelligence - Python]
  M -->|gRPC| P
  X -->|gRPC| M
  A --> K[Kafka: domain events]
  M --> K
  K --> R
  A --> Q[RabbitMQ: jobs]
  M --> Q
  Q --> P
  A --> D[(PostgreSQL: owner schemas)]
  M --> D
  R --> D
  I --> D
  X --> D
```

Arrows indicate target responsibilities, not deployed endpoints. Each service has a separate DB login and owned schema even though one database instance is shared. Identity, ingestion (raw archive), memory (canonical facts, projects, education, graph), retrieval (derived index/context), intelligence (ML execution, no authority to activate facts), integration (MCP/export). Start with archive vertical slice, then memory/export, then continuous sync; separate services are introduced only for actual functionality. The frontend is a presentation/BFF, not domain authority.

## Internal structure
`services/<name>/internal/domain`, `application/<feature>`, `ports` (or interfaces beside consumers), `adapters/{inbound,outbound}`, `cmd/<service>` in Go. Python equivalent `src/<name>/{domain,application,ports,adapters}` with typed protocols. Dependency arrows point inwards. DTOs and contracts are not domain entities. Shared code restricted to generated contracts and narrow infrastructure utilities.

## Communication
REST versioned public interfaces; internal gRPC with deadline and authentication. Kafka fact events (past tense) keyed by aggregate, per-aggregate sequence, versioned schema. RabbitMQ explicit work commands, retry and dead-letter policy. Persist outbox with domain commit; publish with broker ack; deduplicate inbox with domain transaction; never claim end-to-end exactly-once. Projectors fetch authorized data by ID, enforce workspace; no raw sensitive payload in retained events. Deletion events invalidate derived data; privacy/retention documented. Eventual consistency and replay/reconciliation visible to users.

## Retrieval
FTS and pgvector fusion (initial RRF baseline); temporal validity and workspace ACLs; bounded graph traversal and reranking; context budget and evidence. Canonical graph stays in Memory, projected graph in Retrieval. Exact scoring and thresholds require benchmarks. FTS is not BM25. ML provider/version and embedding dimensions tracked. Local processing is default.

## Security and operations
Private ingress, NGINX, local sessions and scoped tokens; service authorization is mandatory. DB privilege checks and migrations per service; no shared superuser at runtime. Use consistent DB/archive backups, deletion ledger, restore tests. Compose optional profiles; Kubernetes after acceptance and measured sizing. OTel traces/metrics, Prometheus, Grafana; no PII in logs or metric labels. Single-instance DB and brokers are not HA. Full stack resource budget must be measured.

## Open decisions
Exact service libraries/versions, gRPC schemas, authentication implementation, event catalog, embedding model and tokenizers, backup/key management and final server sizing are not yet selected. See ADR register. The foundation does not implement these.

## Archive iteration
[ADR-0011](adr/0011-archive.md) defines the implemented local boundary and future lifecycle controls. OpenTofu will provision infrastructure and Ansible will configure servers. The local CLI calls the loopback adapter directly; NGINX remains the planned external gateway. The owner's execution order supersedes the phase numbering in §37: archive → memory/facts → portable context → sync → MCP → hybrid/temporal retrieval.
