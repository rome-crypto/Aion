# Local archive / Локальный архив

Linux, Go 1.27.5 (automatic toolchain download supported), Make, GCC, Git, OpenSSL, Python 3.13, Docker Compose v2+. Use a fresh local development database and synthetic data only. / Только новая тестовая БД и синтетические данные. Команды запускаются из корня репозитория.

```sh
make check test audit
make init-archive   # once / один раз: .env.archive, mode 0600
make db migrate
make integration    # before starting server / до запуска сервера
make run
```

Second shell / Во втором терминале:

```sh
. ./.env.archive
export AION_TOKEN
unset ADMIN_PASSWORD ARCHIVE_PASSWORD
bin/aion doctor
bin/aion import demo /absolute/path/to/synthetic.json
bin/aion conversations list
bin/aion search архив
bin/aion conversations show CONVERSATION_UUID
bin/aion report JOB_UUID
```

`make integration` generates its own synthetic JSON and ZIP outside Git, starts the server in a random workspace and uses a disposable PostgreSQL 17 container with tmpfs and a random loopback port. No development volume or `.env.archive` required. Keep HTTP port 18084 free. `status` and `doctor` probe readiness. JSON stdout, errors exit nonzero. Optional numeric offset after `list` or search term; page size 50. Stop server with Ctrl+C, then `docker compose --env-file .env.archive -f compose.archive.yaml stop`. Preserve `.env.archive` with the volume. Loopback only: PostgreSQL 55432, REST 18084. `compose.archive.yaml` is independent of the optional target stack. No pgvector required.

`make integration` создаёт временные JSON/ZIP и запускает сервер в отдельном workspace и временный PostgreSQL 17 в памяти. Том разработки и `.env.archive` не используются. Нужен свободный HTTP-порт 18084. `status` и `doctor` проверяют готовность. Вывод JSON, ошибки возвращают ненулевой код. Для следующей страницы укажи смещение после `list` или поисковой строки (50 записей). Остановка: Ctrl+C, затем команда `stop` выше. Сохрани `.env.archive` вместе с томом. PostgreSQL и HTTP доступны только на loopback. Не загружай личные данные до проверки удаления, резервирования и защиты хранилища.

## Compatibility / Совместимость

Based on public export readers [mapping and parts](https://github.com/ProfSynapse/chatgpt2md/blob/HEAD/chatgpt_exporter.py), [parent chain](https://github.com/Jo1hus/chatgpt-export-to-markdown/blob/HEAD/tool.mjs), [shards](https://github.com/daugaard47/ChatGPT_Conversations_To_Markdown/blob/HEAD/extract_zip.py). Synthetic checks only; no official stable schema assumed. UTF-8 array, `id` or `conversation_id`, `mapping` nodes with `parent`, `message` null or `author.role`, optional `create_time` and string `content.parts`. Other content remains in raw JSON. ZIP root `conversations.json` OR `conversations-<digits>.json`; no extraction; selected entries CRC checked before import. Limits: 64 MiB request, 128 MiB declared expanded total, 4096 entries, 200:1 selected ratio, 4 MiB conversation, 10k nodes, 128 KiB text per message. Invalid conversation skipped, broken syntax stops job; earlier commits survive. Retry same alias/file. `accepted` counts processed conversations including repeats. See [ADR](adr/0011-archive.md) and [REST](../contracts/openapi/archive.yaml).

Проверены синтетические примеры по открытым парсерам, без реального экспорта. Нужен массив диалогов с ID и деревом `mapping` либо ZIP с указанными файлами в корне. Индексируются строковые части, вложения не извлекаются. Лимиты выше. Невалидный диалог пропускается, синтаксическая ошибка останавливает импорт без отката предыдущих диалогов. Повторяй с тем же псевдонимом аккаунта. `accepted` включает повторы.

The optional [background mode](ARCHIVE-IMPORTS.md) resumes an interrupted job via RabbitMQ and uses the same size limits. / Опциональный [фоновый режим](ARCHIVE-IMPORTS.md) продолжает прерванное задание через RabbitMQ с теми же лимитами.

## Forget one local account / Удаление локального архива аккаунта

For an existing development instance, stop Ingestion and run `make db migrate` before restarting. Preview with the normal token. `forget` without confirmation is read-only. Counts include structural nodes. DELETE is disabled by default; enable it only for the maintenance session with a distinct locally generated token and the initialized `AION_LEDGER_DIR` from the [backup runbook](ARCHIVE-BACKUP.md). The optional file below is ignored by Git; keep it private and outside backups of ordinary CLI credentials.

Для обновления останови Ingestion и выполни `make db migrate`. Без `--confirm` команда только показывает объём удаления, включая структурные узлы. Для удаления нужны отдельный токен и настроенный `AION_LEDGER_DIR` из [инструкции по резервному копированию](ARCHIVE-BACKUP.md). По умолчанию операция отключена. Для тестовой сессии создай закрытый файл один раз и запусти сервер:

```sh
(umask 077; set -C; openssl rand -hex 32 > .env.erasure)
export AION_ERASE_TOKEN="$(cat .env.erasure)"
make run
```

In the configured CLI shell / Во втором терминале с настроенным `AION_TOKEN`:

```sh
bin/aion forget demo
# Only after reviewing counts, replace REVISION with the returned UUID.
# Только после проверки замени REVISION на полученный UUID.
AION_ERASE_TOKEN="$(cat .env.erasure)" bin/aion forget demo --confirm REVISION
```

Stop the server, `unset AION_ERASE_TOKEN` and restart normally to disable erasure. `409` means an import is active; `412` requires a new preview. The command deletes the local account, conversations, message versions, search entries and job reports. It does not touch the provider, source files, other accounts, backups or WAL. A new explicit import recreates the alias with a new UUID. [ADR-0012](adr/0012-erasure.md).

Для отключения останови сервер, выполни `unset AION_ERASE_TOKEN` и перезапусти его. `409` — идёт импорт, `412` — повтори просмотр. Удаляются локальные диалоги, версии, поисковые записи и отчёты этого аккаунта. Исходные файлы, аккаунт у провайдера, другие аккаунты, WAL и копии остаются. Новый импорт создаст новый UUID.

`503` can mean the ledger is busy or needs reconciliation. See [backup and recovery](ARCHIVE-BACKUP.md) before repeating the request. / `503` может означать, что журнал занят или требуется сверка. Перед повтором см. [восстановление](ARCHIVE-BACKUP.md).
