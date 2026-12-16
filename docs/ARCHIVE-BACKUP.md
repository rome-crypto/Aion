# Archive backup and recovery / Резервное копирование архива

This runbook covers the dedicated Archive PostgreSQL 17 database after migration 003. A single `pg_dump` snapshot of the `ingestion` schema streams into encrypted Restic storage. It includes accounts, raw conversations, versions, jobs, unfinished background inputs (since migration 004), search definitions and the ledger at snapshot time. PostgreSQL rebuilds indexes during recovery. The tools require Linux, Docker, Python 3 and Restic 0.18 (tested with 0.18.0). Run the drill with synthetic data until operational acceptance is complete.

Инструкция относится к отдельной PostgreSQL 17 архива после миграции 003. Согласованный `pg_dump` схемы `ingestion` передаётся потоком в зашифрованный Restic. В копии — аккаунты, исходные диалоги, версии, задания, файлы незавершённых фоновых импортов (с миграции 004), определения индексов и журнал на момент снимка. Индексы пересоздаются при восстановлении. Нужны Linux, Docker, Python 3 и Restic 0.18 (проверен 0.18.0). До эксплуатационной приёмки используй синтетические данные.

## Set up once / Первичная настройка

Stop Ingestion, run `make db migrate`, and provision three locations outside the checkout: the authoritative deletion ledger on a separate durable, encrypted filesystem; the Restic repository on independent storage; and the password file separately from both. The ledger filesystem must provide working `flock`, atomic rename and `fsync`. Mount it before use. The operator and the Ingestion process must use the **same** private ledger directory. Never initialize a replacement ledger to bypass a missing or pending checkpoint.

Останови Ingestion, выполни `make db migrate` и подготовь три места вне репозитория: актуальный журнал удаления на отдельной устойчивой зашифрованной ФС, хранилище Restic и файл с паролем отдельно от обоих. Журналу нужны рабочие `flock`, атомарное переименование и `fsync`. Сначала подключи носитель. Оператор и Ingestion должны использовать **один и тот же** закрытый каталог журнала. Не создавай новый журнал взамен потерянного или несверенного.

Replace the example paths with the actual locations / Замени примеры путей на реальные:

```sh
export AION_LEDGER_DIR=/mnt/independent-ledger/aion
repo=/mnt/backup/aion-restic
key=/mnt/keys/aion-restic.password
install -d -m 700 "$AION_LEDGER_DIR"
(umask 077; set -C; openssl rand -hex 32 > "$key")
restic -r "$repo" --password-file "$key" init
source_db=$(docker compose --env-file .env.archive -f compose.archive.yaml ps -q db)
python3 scripts/archive-backup.py --ledger "$AION_LEDGER_DIR" init-ledger "$source_db"
```

Keep the original password recoverable separately. Store the `WORKSPACE` UUID and deployment configuration separately under access control. The database backup does not include `.env.archive`, cluster roles' passwords, source exports, broker state or attachments.

Храни пароль с возможностью восстановления отдельно. Сохрани UUID `WORKSPACE` и конфигурацию развёртывания отдельно с контролем доступа. В копию БД не входят `.env.archive`, пароли ролей кластера, исходные экспорты, состояния брокеров и вложения.

## Backup, verify and recover / Копирование, проверка и восстановление

```sh
snapshot=$(python3 scripts/archive-backup.py --ledger "$AION_LEDGER_DIR" \
  backup "$source_db" --repo "$repo" --password-file "$key")
restic -r "$repo" --password-file "$key" check --read-data
recovered=$(python3 scripts/archive-backup.py --ledger "$AION_LEDGER_DIR" \
  restore "$snapshot" --repo "$repo" --password-file "$key")
docker exec "$recovered" psql -XAt -U postgres aion -c \
  'SELECT (SELECT count(*) FROM ingestion.accounts), (SELECT count(*) FROM ingestion.account_deletions)'
# After inspection / После проверки:
docker stop "$recovered"
```

For an older snapshot, use its full ID from `restic snapshots --json`. A successful restore prints the ID of a **new quarantined container** with PostgreSQL on tmpfs, no network or published ports and no Ingestion login. The tool checks the repository stream, requires the authoritative ledger to cover all tombstones in the snapshot, applies it transactionally by account UUID, and verifies the result before returning the container ID. The recovered database gets a new lineage; it cannot repair the source ledger. The container is for inspection or extraction of already-reconciled data by the operator. Stopping it discards it. No in-place restore or automatic promotion is supported. Ensure enough RAM and protect swap for a drill. If interrupted by a host or process failure, quarantines are identifiable by the Docker label `org.aion.archive.quarantine=true`.

Для старого снимка возьми его полный ID из `restic snapshots --json`. При успехе команда выдаёт ID **нового изолированного контейнера**: PostgreSQL на tmpfs, без сети, опубликованных портов и входа роли Ingestion. Команда проверяет чтение снимка и полноту журнала относительно снимка, транзакционно применяет журнал по UUID аккаунтов и сверяет результат до выдачи ID. Восстановленная БД получает новый идентификатор происхождения и не может сверять журнал исходной БД. Контейнер предназначен для проверки или извлечения уже очищенных данных оператором; остановка уничтожает временную БД. Восстановление поверх существующей БД и автоматическое переключение не поддерживаются. Для проверки нужны достаточный объём RAM и защищённый swap. Изоляты, оставшиеся после сбоя процесса или хоста, можно найти по Docker-метке `org.aion.archive.quarantine=true`.

## Interrupted deletion / Прерванное удаление

Before committing an erasure, Ingestion durably marks the independent ledger pending. If a failure leaves this marker, backup, restore and erasure stop. Reconcile only against the **original authoritative database**, never a copy:

До фиксации удаления Ingestion сохраняет в независимом журнале отметку о незавершённой операции. При сбое с такой отметкой блокируются копирование, восстановление и удаление. Сверяй только с **исходной рабочей БД**, а не с копией:

```sh
python3 scripts/archive-backup.py --ledger "$AION_LEDGER_DIR" repair-ledger "$source_db"
```

The tool waits for any in-flight database erasure transaction and checks that existing tombstones have not changed. If the original database is lost while the ledger is pending, or the authoritative ledger itself is unavailable, the restore remains blocked. Never roll the ledger back from a snapshot: an older ledger that still covers a selected older backup cannot be distinguished from the current ledger without an independent freshness authority. This slice relies on the current durable ledger. Backup and restore hold its lock, so concurrent erasure requests may return `503`; preview again before retrying.

Команда ждёт завершения незаконченной транзакции удаления и проверяет неизменность известных записей журнала. Если исходная БД потеряна при незавершённой операции или недоступен сам актуальный журнал, восстановление остаётся заблокированным. Не откатывай журнал из снимка: устаревший журнал, покрывающий выбранную старую копию, невозможно отличить от актуального без отдельного источника актуальности. Здесь требуется действующий устойчивый журнал. Пока копирование или восстановление удерживает его блокировку, удаление может вернуть `503`; перед повтором снова проверь объём удаления.

Scheduled runs, off-host provisioning, retention and key-loss drills still need operational setup. The policy target is seven daily, four weekly and six monthly snapshots. RPO ≤24 h and RTO ≤2 h have not been measured. Test the slice with `make backup-integration`.

Расписание, настройка внешнего хранилища, применение политики хранения и учения по потере ключа пока не настроены. Цель политики — семь ежедневных, четыре еженедельные и шесть ежемесячных снимков. RPO ≤24 ч и RTO ≤2 ч не измерялись. Проверка итерации: `make backup-integration`.
