#!/usr/bin/env bash
# Disposable PostgreSQL, never the developer's volume or credentials.
set -euo pipefail
unset AION_RABBIT_PASSWORD AION_RABBIT_PORT
export POSTGRES_DB=aion
export POSTGRES_PASSWORD=$(openssl rand -hex 32)
export ARCHIVE_PASSWORD=$(openssl rand -hex 32)
export WORKSPACE=$(cat /proc/sys/kernel/random/uuid)
export AION_TOKEN=$(openssl rand -hex 32)
export AION_ERASE_TOKEN=$(openssl rand -hex 32)
ledger=$(mktemp -d)
container=
broker=
cleanup() {
    if [[ -n $broker ]]; then docker rm -f "$broker" >/dev/null; fi
    if [[ -n $container ]]; then docker stop "$container" >/dev/null; fi
    rm -f "$ledger/lock" "$ledger/state.json"
    rmdir "$ledger"
}
trap cleanup EXIT
container=$(docker run --rm -d -e POSTGRES_DB -e POSTGRES_PASSWORD -e ARCHIVE_PASSWORD \
    --tmpfs /var/lib/postgresql/data -p 127.0.0.1::5432 postgres:17)
export AION_LEDGER_DIR="$ledger"
unset POSTGRES_PASSWORD
export AION_TEST_CONTAINER="$container"
AION_DB_PORT=$(docker port "$container" 5432/tcp | cut -d: -f2)
[[ $AION_DB_PORT =~ ^[0-9]+$ ]]
export AION_DB_PORT
for _ in {1..60}; do
    if docker exec "$container" pg_isready -h 127.0.0.1 -U postgres -d aion >/dev/null; then break; fi
    sleep .25
done
for pass in 1 2; do
    make migrate PSQL="docker exec -i $container psql -X -v ON_ERROR_STOP=1 -U postgres aion"
done
python3 scripts/archive-backup.py --ledger "$ledger" init-ledger "$container"
AION_TEST_DB=yes go test -race -count=1 ./services/ingestion/internal/postgres
python3 tests/archive.py
if [[ ${AION_TEST_JOBS:-} == yes ]]; then
    export AION_RABBIT_PASSWORD=$(openssl rand -hex 32)
    export RABBITMQ_DEFAULT_PASS="$AION_RABBIT_PASSWORD"
    broker=$(docker create -e RABBITMQ_DEFAULT_USER=aion_jobs -e RABBITMQ_DEFAULT_PASS \
        -e 'RABBITMQ_SERVER_ADDITIONAL_ERL_ARGS=+S 2:2 +A 4' -e 'RABBITMQ_CTL_ERL_ARGS=+S 2:2' \
        --tmpfs /var/lib/rabbitmq -p 127.0.0.1::5672 \
        rabbitmq:4.2-alpine@sha256:260a1a45e055e8481ca5665bc4468e94b094200f6a58f11e3be0839adf702011)
    docker start "$broker" >/dev/null
    export AION_TEST_BROKER="$broker"
    AION_RABBIT_PORT=$(docker port "$broker" 5672/tcp | cut -d: -f2)
    [[ $AION_RABBIT_PORT =~ ^[0-9]+$ ]]
    export AION_RABBIT_PORT
    ready=no
    for _ in {1..30}; do
        if docker exec "$broker" sh -ec \
            '[ -s /var/lib/rabbitmq/.erlang.cookie ] && rabbitmq-diagnostics -q check_running' >/dev/null 2>&1; then
            ready=yes
            break
        fi
        sleep .25
    done
    if [[ $ready != yes ]]; then
        docker logs --tail 20 "$broker" >&2
        exit 1
    fi
    python3 tests/jobs.py
fi
