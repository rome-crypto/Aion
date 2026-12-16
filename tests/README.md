# tests

`make test` checks Go and dependency boundaries. `make integration` runs PostgreSQL rollback and CLI/HTTP acceptance checks against disposable PostgreSQL 17 on tmpfs (Docker required, HTTP port 18084 must be free). This includes concurrent erasure, ledger failure and workspace isolation. See [setup](../docs/ARCHIVE.md).

`make backup-integration` also requires Restic 0.18 and checks old-snapshot deletion replay, retained accounts and search, retry/reconciliation, unusable ledgers, a wrong password and corrupt data. Restores use separate networkless PostgreSQL containers. / Проверка восстановления использует Restic 0.18 и отдельные контейнеры PostgreSQL без сети. See [backup runbook / инструкцию](../docs/ARCHIVE-BACKUP.md).

`make jobs-integration` adds a disposable RabbitMQ 4.2 broker and checks acceptance during broker downtime, redelivery after worker termination, committed progress, scoped job reports, bounded retries and dead-lettering. / Проверка фоновых импортов запускает отдельный RabbitMQ 4.2 и проверяет сбой брокера, прерывание worker, прогресс, границы workspace, повторы и очередь ошибок. See [background imports / фоновые импорты](../docs/ARCHIVE-IMPORTS.md).
