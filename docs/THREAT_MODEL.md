# Threat model (initial, not audited)
Assets: raw conversations, memory, credentials, embeddings, backups, audit metadata. Trust boundaries: browser/client → NGINX → services → DB/brokers; ML provider and external client; operator and backup storage. All archive content and model outputs untrusted.

| Threat | Required control | Verification |
|---|---|---|
| Unauthorized workspace or schema access | Authz on each boundary, distinct DB role, deny defaults | Cross-workspace and DB privilege tests |
| Secret/PII leak to logs, queues, exports or cloud | Minimize event payload, filters, preview, scoped policy, local ML | Canary secret tests, log review |
| Prompt injection / memory poisoning | Untrusted evidence, typed validation, review candidate, no automatic privileged tools | Adversarial fixture |
| Malicious ZIP/JSON/files | Size/depth/entry limits, path checks, stream parsing | Zip bomb/traversal tests |
| SSRF/XSS/CSRF/SQLi | Allowlisted connectors, output escaping, CSRF, parameterized SQL | Security tests |
| Duplicate or lost delivery | Outbox/inbox, ACK after commit, retries/DLQ | Failure injection/replay tests |
| Deleted facts restored | Derived cleanup, tombstone ledger and retention | Restore + delete test |
| Supply chain | Locked dependencies, SBOM/scanning, reviewed skills | Release review |

Residual risks: single DB/broker nodes, malicious authorized owner/client, undiscovered secrets, UI changes in connectors, resource exhaustion. No production or public exposure until controls are implemented and verified.
