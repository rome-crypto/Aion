# AION
**Независимая инфраструктура персональной памяти ИИ.**

Система для хранения истории, извлечения подтверждаемой памяти, поиска и переноса контекста между аккаунтами и моделями. Local-first, без обязательных платных API.

**Статус: Foundation / pre-alpha.** Продукт ещё не реализован; есть ТЗ, архитектурные решения, правила агентов и стартовая инфраструктура. Репозиторий приватный до первого релиза и решения владельца.

[English](README.md) · [ТЗ](docs/SPECIFICATION.md) · [Архитектура](docs/ru/ARCHITECTURE.md) · [Дорожная карта](ROADMAP.md) · [Запуск](docs/ru/QUICKSTART.md)

Стек: Go + Python, Next.js/TypeScript, PostgreSQL + pgvector, Kafka для событий, RabbitMQ для работ, REST/gRPC, NGINX, OpenTelemetry/Prometheus/Grafana. Микросервисы, Hexagonal + DDD + Vertical Slices, Docker Compose, затем Kubernetes. Никаких реальных архивов или токенов в Git. MIT.
