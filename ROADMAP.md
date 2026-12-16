# AION Roadmap / Дорожная карта

Only two statuses: [x] Сделано / Done; [ ] Не сделано / Not done. Partial work remains unchecked. Foundation files present are not runtime verification.

## 0. Foundation
- [x] Approved stack recorded; 42-section revised specification
- [x] Initial ADRs, architecture, threat model, agent rules and custom skills
- [x] Initial repository templates, Compose profiles, foundation validator and CI definition
- [x] Create private GitHub repository and push initial commit
- [ ] Verify Compose profiles on actual Debian, size CPU/RAM/disk
- [ ] Verify CI on GitHub and OpenCode skill discovery on installed version
- [ ] Pin supported Go/Python/Node toolchain and dependency versions with first slice
- [ ] Define initial OpenAPI/Protobuf/event contracts and schema migration tooling
- [ ] Establish identity boundary and secret provisioning

## 1. Archive MVP
- [x] Go workspace, CLI and PostgreSQL 17 development stack; migration replay
- [x] Bounded streaming mapping JSON / root ZIP, CRC, raw objects (synthetic tests)
- [x] Account and workspace separation, parent branches, versions, idempotent retry
- [x] Synchronous jobs, partial reports, failure recovery, CLI and REST RU/EN FTS
- [ ] Validate owner-authorized export variants locally; attachment metadata
- [x] Optional resumable JSON/ZIP imports within existing limits, PostgreSQL command outbox, RabbitMQ retry and DLQ
- [ ] Larger imports, cancellation and validated provider sync checkpoints
- [x] Local ChatGPT account erasure: scoped preview, explicit revision, cascade and transactional deletion ledger
- [x] Disposable PostgreSQL integration tests: competing deletes, ledger failure, workspace isolation
- [x] Encrypted Restic backup and synthetic isolated restore drill with independent deletion ledger replay
- [ ] Scheduled backups, off-host operations, retention and measured RPO/RTO
- [ ] Privacy acceptance: backup expiry, deletion of derived copies and verified recovery

## 2. Memory and migration MVP
- [ ] Memory types, statuses, versions, provenance, validity timestamps
- [ ] Review candidates, manual CRUD, source-aware export filters
- [ ] Migration profiles, manifests/checksums, restoration checklist
- [ ] Practical migration validation; encrypted backup and deletion tests

## 3. Continuous synchronization (early priority)
- [ ] Chromium MV3 authorized visible conversation connector
- [ ] Offline queue, version changes, replay and coverage reports
- [ ] Supported OpenCode and Codex session formats; checkpoint/rescan
- [ ] Mobile manual/PWA fallback, clear native app limitations

## 4. Integrations
- [ ] Versioned MCP stdio/HTTP, scopes and confirmation policy
- [ ] CLI commands and integration token management
- [ ] OpenCode/Codex verification and portable export fallback

## 5. Retrieval and intelligence
- [ ] Python service and model/provider ports, local embeddings, budgets
- [ ] Chunking, pgvector, model versioning and indexing jobs
- [ ] Hybrid fusion, reranking, token-budgeted context and explainability
- [ ] RabbitMQ jobs, Kafka outbox/inbox and replay with integration tests

## 6. Web
- [ ] Next.js, EN/RU i18n, dark/light, accessible mobile design
- [ ] Dashboard, archive, memory explorer, context playground
- [ ] Projects, education, migration center, settings

## 7. Advanced memory
- [ ] Temporal as-of queries, conflicts and version transitions
- [ ] Graph entities/edges and bounded graph retrieval
- [ ] Project and learning memory with evidence
- [ ] Advanced policies, observability and operational drills

## 8. Research and release
- [ ] Synthetic 10k/100k/1M datasets; quality, latency and budget benchmarks
- [ ] Ablation and reproducible research report
- [ ] Full security audit, E2E/contract/load tests, SBOM, release artifacts
- [ ] OpenTofu resource provisioning and Ansible server configuration
- [ ] Kubernetes design and validation after Compose is stable
- [ ] First stable release; owner approval to make repository public
