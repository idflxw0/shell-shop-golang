# shell-shop-golang — shortcuts for the Docker-only Go workflow.
# Every Go command runs inside the "go" compose service, so Go is never needed on the host.

SHELL := /bin/sh
.DEFAULT_GOAL := help

DC     := docker compose
GO     := $(DC) exec -T go go
GO_TTY := $(DC) exec go go

# Optional: restrict `logs` / `restart` to one service, e.g. make logs SERVICE=go
SERVICE ?=

.PHONY: help up down restart ps logs sh version fmt vet test cover build tidy run-server seed run-client run-admin db db-reset db-query dist go

# ---------------------------------------------------------------- Compose

help: ## Show this list
	@echo "shell-shop-golang"
	@echo
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'
	@echo
	@echo 'Raw Go command:  make go ARGS="test ./internal/store"'

up: ## Start go + database + mailpit in the background
	$(DC) up -d

down: ## Stop and remove the containers (database data is kept)
	$(DC) down

restart: ## Restart containers (SERVICE=go to target one)
	$(DC) restart $(SERVICE)

ps: ## Show container status
	$(DC) ps

logs: ## Follow logs (SERVICE=go to target one)
	$(DC) logs -f $(SERVICE)

sh: ## Open a shell inside the go container
	$(DC) exec go sh

# ---------------------------------------------------------------- Go

version: ## Print the Go version inside the container
	$(GO) version

fmt: ## Format all Go files
	$(GO) fmt ./...

vet: ## Run the Go static checks
	$(GO) vet ./...

test: ## Run the tests
	$(GO) test ./...

cover: ## Run the tests with coverage
	$(GO) test -cover ./...

build: ## Compile every package (no binaries written)
	$(GO) build ./...

tidy: ## Sync go.mod/go.sum with the imports
	$(GO) mod tidy

run-server: ## Run the HTTP API
	$(GO_TTY) run ./cmd/server

seed: ## Create the administrator and the demo products (safe to re-run)
	$(GO_TTY) run ./cmd/server seed

run-client: ## Run the client TUI
	$(GO_TTY) run ./cmd/client

run-admin: ## Run the admin TUI
	$(GO_TTY) run ./cmd/admin

go: ## Run any Go command: make go ARGS="test ./..."
	$(GO) $(ARGS)

# ---------------------------------------------------------------- Database

db: ## Open psql on the dev database
	$(DC) exec database sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

db-reset: ## Wipe the dev database (drops every table, dev only)
	$(DC) exec -T database sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB" -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"'

db-query: ## Run one SQL query: make db-query SQL="SELECT * FROM users WHERE role = 'admin'"
	@printf '%s\n' "$$SQL" | $(DC) exec -T database sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

# ---------------------------------------------------------------- Delivery

# The archive holds what git considers part of the project: tracked and new files, never the ignored ones
DIST_ZIP ?= shell-shop.zip
dist: ## Build the delivery archive (shell-shop.zip)
	@rm -f $(DIST_ZIP)
	@git ls-files --cached --others --exclude-standard | zip -q -@ $(DIST_ZIP)
	@echo "$(DIST_ZIP): $$(unzip -Z1 $(DIST_ZIP) | wc -l) files, $$(du -h $(DIST_ZIP) | cut -f1)"

