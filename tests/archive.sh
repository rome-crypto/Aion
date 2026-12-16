#!/usr/bin/env bash
set -euo pipefail
set -a
source .env.archive
unset ADMIN_PASSWORD
set +a
export WORKSPACE=$(cat /proc/sys/kernel/random/uuid)
export AION_TOKEN=$(openssl rand -hex 32)
AION_TEST_DB=yes go test -count=1 ./services/ingestion/internal/postgres
python3 tests/archive.py
