.PHONY: run migrate seed

run:
	@set -e; set -a; \
	if [ -f .env ]; then . ./.env; fi; \
	set +a; \
	go run ./cmd/api

# Keep a DIRECT_DATABASE_URL given on the command line (e.g. prod); .env is only the fallback.
migrate:
	@set -e; incoming="$$DIRECT_DATABASE_URL"; set -a; \
	if [ -f .env ]; then . ./.env; fi; \
	set +a; \
	if [ -n "$$incoming" ]; then DIRECT_DATABASE_URL="$$incoming"; echo "migrate: using DIRECT_DATABASE_URL from environment, not .env" >&2; fi; \
	: "$${DIRECT_DATABASE_URL:?Set DIRECT_DATABASE_URL in the environment or .env}"; \
	goose -dir migrations postgres "$$DIRECT_DATABASE_URL" up

# Mock users (password123) and lifts for local dev only. Never run against production.
seed:
	@set -e; set -a; \
	if [ -f .env ]; then . ./.env; fi; \
	set +a; \
	: "$${DIRECT_DATABASE_URL:?Set DIRECT_DATABASE_URL in .env}"; \
	goose -dir seeds -table goose_seed_version postgres "$$DIRECT_DATABASE_URL" up
