# Background imports / Фоновые импорты

The regular synchronous CLI import remains the default. Opt into the background worker with a private RabbitMQ credential and a dedicated local broker. For an existing Archive instance, stop Ingestion and run `make db migrate` first (through migration 004). Do not downgrade while jobs are pending.

Обычный синхронный импорт остаётся режимом по умолчанию. Фоновый worker включается отдельным паролем и локальным RabbitMQ. Для существующего архива сначала останови Ingestion и выполни `make db migrate` (до миграции 004 включительно). Не запускай старую версию, пока есть незавершённые задания.

Run once to generate the broker password and start the optional broker / Создай пароль один раз и запусти брокер:

```sh
(umask 077; set -C; openssl rand -hex 32 > .env.jobs)
export AION_RABBIT_PASSWORD="$(cat .env.jobs)"
make jobs
make run
```

Keep the password with protected deployment configuration. PostgreSQL and HTTP still use their existing loopback ports; the AMQP listener binds only to `127.0.0.1:55672`. No management port is published. RabbitMQ 4.2.9 and `amqp091-go` v1.17.0 were tested. The broker password config is used at first broker initialization; replacing `.env.jobs` does not rotate a password in an existing volume.

Храни пароль с защищённой конфигурацией. PostgreSQL и HTTP используют прежние loopback-порты; AMQP слушает только `127.0.0.1:55672`. Порт управления не опубликован. Проверено с RabbitMQ 4.2.9 и `amqp091-go` v1.17.0. Пароль применяется при первом запуске брокера: замена `.env.jobs` не меняет пароль в существующем томе.

In the configured CLI shell / В терминале с настроенным `AION_TOKEN`:

```sh
bin/aion import demo /absolute/path/to/synthetic.zip --background
bin/aion report JOB_UUID
```

REST: `POST /api/v1/imports?account=demo&mode=background` accepts the same JSON/ZIP formats and 64 MiB request limit as synchronous import. `202 Accepted` means PostgreSQL committed the job and input; poll `Location` for `queued`, `running`, `completed` or `failed`, with committed counts and rejected record ordinals. The API can accept jobs while RabbitMQ is temporarily offline. Each workspace can hold four pending/running background jobs, with one active import per account. `429` means the queue is full or the upload handler is busy; `409` means an import already owns the account. Erasure of that account is refused until the job finishes. An upload accepted with `202` can still fail validation when processed.

REST: `POST /api/v1/imports?account=demo&mode=background` принимает те же JSON/ZIP и до 64 МиБ, что синхронный импорт. `202 Accepted` означает, что PostgreSQL сохранил задание и файл; по `Location` можно узнать `queued`, `running`, `completed` или `failed`, сохранённые счётчики и номера отклонённых записей. API принимает задачи при временной недоступности RabbitMQ. На workspace допускается четыре незавершённых фоновых задания и один активный импорт на аккаунт. `429` — заполнена очередь или занят обработчик загрузки; `409` — для аккаунта уже есть импорт. До завершения задания удалить этот аккаунт нельзя. Проверка содержимого после ответа `202` может завершиться ошибкой.

## Recovery and limits / Восстановление и ограничения

PostgreSQL is authoritative for input, status and the committed record cursor. After interruption the worker uses the same job ID, re-reads the exact stored input and skips writes up to that cursor. Transient processing errors retry with delays of 1 and 2 seconds, at most three processing attempts; syntax/size failures go straight to `failed`. Terminal inputs are removed from the live database transactionally. WAL and backups can still contain old bytes and follow the [backup policy](ARCHIVE-BACKUP.md).

PostgreSQL хранит исходный файл, статус и позицию последней зафиксированной записи. После сбоя worker использует тот же ID задания, перечитывает сохранённый файл и пропускает запись уже обработанных элементов. Временные ошибки повторяются с задержками 1 и 2 секунды, всего до трёх попыток. Ошибки формата или размера сразу приводят к `failed`. При завершении файл задания удаляется из рабочей БД в одной транзакции. Старые байты могут оставаться в WAL и копиях — действует [политика резервирования](ARCHIVE-BACKUP.md).

RabbitMQ messages hold only a job UUID and a dispatch UUID. The workspace queue uses manual acknowledgements and a bounded dead-letter queue (up to 1,000 metadata-only messages). The job report is authoritative for failures. An outstanding command is eligible for republication ten minutes after confirmation, including after loss of the broker volume. Quarantine recovery resets dispatch metadata so recovered unfinished jobs can be published if the restored database is subsequently promoted by the operator. Keep the durable broker volume for ordinary restarts.

В RabbitMQ передаются только UUID задания и отправки. Для очереди workspace используются ручные подтверждения и очередь ошибок (до 1000 сообщений только с метаданными). Источник сведений об ошибке — отчёт задания. Незавершённая команда может быть отправлена снова через десять минут после подтверждения — в том числе при потере тома RabbitMQ. При восстановлении в изоляте сбрасываются метаданные отправки, чтобы оставшиеся задания могли быть отправлены после отдельного переключения на восстановленную БД. Для обычных перезапусков сохраняй том брокера.

This slice has one background consumer per workspace. It does not expose cancellation, retry of a terminal job without re-upload, or larger uploads. The worker re-parses the prefix on resume; it does not seek to a byte offset. The PostgreSQL-staged upload is bounded but read into memory on enqueue and processing. Verify with `make jobs-integration` before starting Ingestion on port 18084.

В этой итерации работает один фоновый consumer на workspace. Нет отмены, перезапуска завершённого задания без повторной загрузки и поддержки файлов сверх лимита. При продолжении worker перечитывает префикс, без перехода на байтовое смещение. Файл временно хранится в PostgreSQL, а при приёме и обработке читается в память. Проверка — `make jobs-integration` при свободном порте 18084.
