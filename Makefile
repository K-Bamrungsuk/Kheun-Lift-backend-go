.PHONY: run run-api run-ai-verifier eval-ai-verifier migrate migrate-status prod-status prod-migrate seed reset-db

# Goes into a service's folder and loads its .env.
enter = set -e; cd services/$(1); set -a; if [ -f .env ]; then . ./.env; fi; set +a

# Keep a DIRECT_DATABASE_URL given on the command line (e.g. prod); .env is only the fallback.
load_db_url = incoming="$$DIRECT_DATABASE_URL"; $(call enter,api); \
  if [ -n "$$incoming" ]; then DIRECT_DATABASE_URL="$$incoming"; echo "$@: using DIRECT_DATABASE_URL from environment, not .env" >&2; fi; \
  : "$${DIRECT_DATABASE_URL:?Set DIRECT_DATABASE_URL in the environment or .env}"; \
  echo "$@: database $${DIRECT_DATABASE_URL\#\#*@}" >&2

# Prod's direct URL is pasted at the prompt, so it never lands in a file or the shell history.
prod_db_url = set -e; cd services/api; trap 'stty echo 2>/dev/null' EXIT; trap 'exit 130' INT; \
  printf 'Prod DIRECT_DATABASE_URL (hidden): ' >&2; \
  stty -echo 2>/dev/null || true; read -r DIRECT_DATABASE_URL; stty echo 2>/dev/null || true; echo >&2; \
  : "$${DIRECT_DATABASE_URL:?No URL given}"; \
  echo "$@: database $${DIRECT_DATABASE_URL\#\#*@}" >&2

# Both services in one terminal; Ctrl+C stops both.
run:
	@$(MAKE) --no-print-directory -j2 run-api run-ai-verifier

run-api:
	@$(call enter,api); go run ./cmd/api

run-ai-verifier:
	@$(call enter,ai-verifier); go run ./cmd/ai-verifier

# Scores the model on the labelled clips: make eval-ai-verifier SPLIT=tune (or test)
eval-ai-verifier:
	@$(call enter,ai-verifier); go run ./cmd/eval $(SPLIT)

migrate:
	@$(load_db_url); goose -dir migrations postgres "$$DIRECT_DATABASE_URL" up

migrate-status:
	@$(load_db_url); goose -dir migrations postgres "$$DIRECT_DATABASE_URL" status

prod-status:
	@$(prod_db_url); goose -dir migrations postgres "$$DIRECT_DATABASE_URL" status

prod-migrate:
	@$(prod_db_url); printf 'Migrate PRODUCTION? [y/N] '; read answer; [ "$$answer" = y ]; \
	goose -dir migrations postgres "$$DIRECT_DATABASE_URL" up

# Mock users (password123) and lifts for local dev only. Never run against production.
# unset: only the .env URL counts, so an exported prod DIRECT_DATABASE_URL cannot be seeded by mistake.
seed:
	@unset DIRECT_DATABASE_URL; $(call enter,api); \
	: "$${DIRECT_DATABASE_URL:?Set DIRECT_DATABASE_URL in .env}"; \
	goose -dir seeds -table goose_seed_version postgres "$$DIRECT_DATABASE_URL" up

# Wipes the dev DB in .env, then migrates and seeds it. Never run against production.
# unset: same reason as seed.
reset-db:
	@unset DIRECT_DATABASE_URL; $(call enter,api); \
	: "$${DIRECT_DATABASE_URL:?Set DIRECT_DATABASE_URL in .env}"; \
	printf 'Wipe every table in %s? [y/N] ' "$${DIRECT_DATABASE_URL##*@}"; read answer; [ "$$answer" = y ]; \
	psql "$$DIRECT_DATABASE_URL" -c 'DROP SCHEMA public CASCADE; CREATE SCHEMA public'; \
	goose -dir migrations postgres "$$DIRECT_DATABASE_URL" up; \
	goose -dir seeds -table goose_seed_version postgres "$$DIRECT_DATABASE_URL" up
