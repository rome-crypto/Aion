# tests

`make test` checks Go and dependency boundaries. `make integration` runs PostgreSQL rollback and CLI/HTTP acceptance checks against disposable PostgreSQL 17 on tmpfs (Docker required, HTTP port 18084 must be free). This includes concurrent erasure, ledger failure and workspace isolation. See [setup](../docs/ARCHIVE.md).
