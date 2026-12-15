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
