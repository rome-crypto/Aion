# AION
**Personal AI Memory Infrastructure** · Your memory. Your infrastructure. Any AI.

A self-hosted, provider-independent memory and context platform for AI assistants. AION aims to preserve personal knowledge, conversations, project state and learning progress across accounts and models.

**Status: Foundation / pre-alpha.** This repository contains specifications, engineering policies and development infrastructure, not a working memory product. No feature or benchmark is claimed implemented until verified. Private until first release and explicit owner approval.

[Русский README](README.ru.md) · [Specification (RU)](docs/SPECIFICATION.md) · [Architecture (EN)](docs/ARCHITECTURE.md) · [Roadmap](ROADMAP.md) · [Quickstart](docs/QUICKSTART.md) · [Security](SECURITY.md)

## Target capabilities
- Import and incrementally synchronize supported AI histories; preserve branches and provenance.
- Versioned, temporal, explainable memory; human review and deletion.
- Hybrid full-text/vector, temporal and graph retrieval; token-budgeted context.
- Portable context bundles, REST, MCP, CLI and accessible web interface.
- Local-first processing, reproducible evaluations and no required paid API.

## Architecture
Go microservices, Python ML, Next.js/TypeScript, PostgreSQL + pgvector (service-owned schemas), Kafka events, RabbitMQ work queues, REST/gRPC, NGINX, OpenTelemetry/Prometheus/Grafana. Hexagonal + pragmatic DDD + Vertical Slices. Docker Compose first; Kubernetes later. See ADRs for decisions and trade-offs.

## Development
Prerequisites: Git, Python 3 (foundation checks), Docker with Compose v2 for optional infrastructure. Go, Python ML and Node tooling will be pinned with the first implemented slice.

```sh
python3 scripts/check-foundation.py
cp .env.example .env
# Replace placeholder credentials before starting any containers.
docker compose --env-file .env config -q
```
See the quickstart for optional profiles. There is intentionally no API or UI to run yet. Do not expose development containers or store real chat archives in this repository.

## License
MIT. Third-party dependencies and model weights retain their own licenses. See [LICENSE](LICENSE).
