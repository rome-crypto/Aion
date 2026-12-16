.PHONY: check config config-all infra infra-stop
check:
	python3 scripts/check-foundation.py
config:
	docker compose --env-file .env config -q
config-all:
	docker compose --env-file .env --profile events --profile jobs --profile observability config -q
infra:
	docker compose up -d postgres
infra-stop:
	docker compose --profile "*" down

DC = docker compose --env-file .env.archive -f compose.archive.yaml
GO_PKGS = ./services/ingestion/... ./cli/...
.PHONY: init-archive db jobs migrate build test run integration backup-integration jobs-integration
init-archive:
	@umask 077; set -Ce; { echo ADMIN_PASSWORD=$$(openssl rand -hex 32); echo ARCHIVE_PASSWORD=$$(openssl rand -hex 32); echo AION_TOKEN=$$(openssl rand -hex 32); echo WORKSPACE=$$(cat /proc/sys/kernel/random/uuid); } > .env.archive
db:
	$(DC) up -d --wait db
jobs:
	$(DC) up -d --wait rabbitmq
PSQL = $(DC) exec -T db psql -X -v ON_ERROR_STOP=1 -U postgres aion
migrate:
	@set -e; for migration in services/ingestion/migrations/*.sql; do \
		echo "Applying $$migration"; $(PSQL) -q < "$$migration"; \
	done
build:
	go build -o bin/aion ./cli
	go build -o bin/ingestion ./services/ingestion
test:
	test -z "$$(gofmt -l services/ingestion cli)"
	go vet $(GO_PKGS)
	python3 tests/boundaries.py
	go test -race $(GO_PKGS)
	go -C services/ingestion mod verify
run: build
	@set -a; . ./.env.archive; unset ADMIN_PASSWORD; exec bin/ingestion
integration: build
	bash tests/archive.sh
backup-integration: export AION_TEST_BACKUP = yes
backup-integration: integration
jobs-integration: export AION_TEST_JOBS = yes
jobs-integration: integration
.PHONY: audit
audit: export GOTOOLCHAIN = go1.27.5
audit:
	go -C services/ingestion run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
	go -C cli run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
