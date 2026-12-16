# Foundation quickstart

Requires Python 3, Git; Docker Compose v2 optional. For the working application use [Archive quickstart](ARCHIVE.md). Below is the optional infrastructure configuration.

1. Run `python3 scripts/check-foundation.py`.
2. Copy `.env.example` to `.env` and replace all placeholder credentials with strong local values. Do not commit `.env`.
3. Run `docker compose --env-file .env config -q`. Add profiles with `--profile events --profile jobs --profile observability` to validate all infrastructure.
4. Optional: `docker compose up -d postgres` to run only PostgreSQL, or `docker compose --profile events --profile jobs --profile observability up -d` for optional infrastructure. No ports exposed by default except Grafana bound to loopback when its profile is enabled. Do not use the latter on a small server without sizing. NGINX is a reviewed placeholder config, not an active gateway.
5. Inspect `docker compose ps` and logs; `docker compose --profile "*" down` stops containers without deleting volumes. Never use `down -v` on real data without explicit backup and approval.

Compose images are proposed version tags, not tested or digest-pinned in this environment. Verify tags, resource needs and security before deployment. See ROADMAP. To check OpenCode, open the repository with your installed client and request a single relevant skill; confirm discovery and permission behavior. No global settings modified.
