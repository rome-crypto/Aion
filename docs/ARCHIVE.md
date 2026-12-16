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

`make integration` generates its own synthetic JSON and ZIP outside Git, starts and stops the server on a random workspace and retains synthetic rows. Run on a test instance only. `status` and `doctor` probe readiness. JSON stdout, errors exit nonzero. Optional numeric offset after `list` or search term; page size 50. Stop server with Ctrl+C, then `docker compose --env-file .env.archive -f compose.archive.yaml stop`. Preserve `.env.archive` with the volume. Loopback only: PostgreSQL 55432, REST 18084. `compose.archive.yaml` is independent of the optional target stack. No pgvector required. The single runtime dependency lib/pq v1.12.3 is MIT.

`make integration` создаёт временные JSON/ZIP и запускает сервер в отдельном workspace; в БД остаются синтетические данные. `status` и `doctor` проверяют готовность. Вывод JSON, ошибки возвращают ненулевой код. Для следующей страницы укажи смещение после `list` или поисковой строки (50 записей). Остановка: Ctrl+C, затем команда `stop` выше. Сохрани `.env.archive` вместе с томом. PostgreSQL и HTTP доступны только на loopback. Не загружай личные данные до проверки удаления, резервирования и защиты хранилища.

## Compatibility / Совместимость

Based on public export readers [mapping and parts](https://github.com/ProfSynapse/chatgpt2md/blob/HEAD/chatgpt_exporter.py), [parent chain](https://github.com/Jo1hus/chatgpt-export-to-markdown/blob/HEAD/tool.mjs), [shards](https://github.com/daugaard47/ChatGPT_Conversations_To_Markdown/blob/HEAD/extract_zip.py). Synthetic checks only; no official stable schema assumed. UTF-8 array, `id` or `conversation_id`, `mapping` nodes with `parent`, `message` null or `author.role`, optional `create_time` and string `content.parts`. Other content remains in raw JSON. ZIP root `conversations.json` OR `conversations-<digits>.json`; no extraction; selected entries CRC checked before import. Limits: 64 MiB request, 128 MiB declared expanded total, 4096 entries, 200:1 selected ratio, 4 MiB conversation, 10k nodes, 128 KiB text per message. Invalid conversation skipped, broken syntax stops job; earlier commits survive. Retry same alias/file. `accepted` counts processed conversations including repeats. See [ADR](adr/0011-archive.md) and [REST](../contracts/openapi/archive.yaml).

Проверены синтетические примеры по открытым парсерам, без реального экспорта. Нужен массив диалогов с ID и деревом `mapping` либо ZIP с указанными файлами в корне. Индексируются строковые части, вложения не извлекаются. Лимиты выше. Невалидный диалог пропускается, синтаксическая ошибка останавливает импорт без отката предыдущих диалогов. Повторяй с тем же псевдонимом аккаунта. `accepted` включает повторы. Большие фоновые импорты пока не поддерживаются.
