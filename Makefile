DB_SSLMODE ?= require

# Load env variables
-include .env

DB_URL ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)&search_path=public

# TypeORM style: Install Atlas CLI locally
init-atlas:
	mkdir -p bin
	wget https://release.ariga.io/atlas/atlas-linux-amd64-latest -O bin/atlas
	chmod +x bin/atlas
	echo "Atlas berhasil diinstal di folder lokal bin/"

# TypeORM style: Generate migration (diff)
migration-generate:
	@if [ -z "$(name)" ]; then echo "name is undefined. Usage: make migration-generate name=my_migration"; exit 1; fi
	./bin/atlas migrate diff $(name) \
		--dir "file://ent/migrate/migrations" \
		--to "ent://ent/schema" \
		--dev-url "docker://postgres/15/dev"

migration-create:
	@if [ -z "$(name)" ]; then echo "name is undefined. Usage: make migration-create name=my_migration"; exit 1; fi
	./bin/atlas migrate new $(name) \
		--dir "file://ent/migrate/migrations"

# TypeORM style: Run migrations
migration-run:
	@./bin/atlas migrate apply \
		--dir "file://ent/migrate/migrations" \
		--url "$(DB_URL)"


# Generate Ent GO
ent-gen:
	go generate ./ent




# 	go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/upsert ./ent/schema

.PHONY: setup mcp-up mcp-config mcp-ping down logs local-status local-migration-status run create-admin migration-run migration-status docs-check docs-check-changes

docs-check:
	python3 scripts/check_docs.py

docs-check-changes:
	@if [ -z "$(BASE)" ]; then echo "Usage: make docs-check-changes BASE=<commit-dasar>"; exit 1; fi
	python3 scripts/check_docs.py --base "$(BASE)"

# Start the Go application locally.
run:
	go run main.go

# Inspect migration history without changing the database.
migration-status:
	@./bin/atlas migrate status \
		--dir "file://ent/migrate/migrations" \
		--url "$(DB_URL)"

# Explicitly provision an admin using ADMIN_NAME/ADMIN_EMAIL/ADMIN_PASSWORD from the environment or .env.
create-admin:
	go run ./cmd/create-admin

# Bootstrap local data only when DB_HOST targets the Compose postgres service.
up:
	python3 scripts/setup_stack.py
	$(MAKE) mcp-config
	$(MAKE) mcp-ping

# Stop local services while preserving database/cache volumes.
down:
	docker compose down

# Apply DB_*/REDIS_* settings only to MCP, without running migrations or seeds.
mcp-up:
	docker compose up -d --build --no-deps --force-recreate --wait mcp-postgres mcp-redis
	$(MAKE) mcp-config
	$(MAKE) mcp-ping

logs:
	docker compose logs -f app migrate seed

local-status:
	docker compose ps -a

# Always targets the Compose PostgreSQL service, not DB_HOST from .env.
local-migration-status:
	@python3 scripts/local_migration_status.py

# Register project-scoped MCP endpoints without overwriting other servers.
mcp-config:
	python3 scripts/configure_mcp.py --register-codex

# True MCP initialize/tool calls from a separate diagnostic client, not psql/redis-cli.
mcp-ping:
	@docker compose exec -T mcp-postgres ./mcp-ping
