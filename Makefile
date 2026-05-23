.PHONY: all build run test clean migrate

APP_NAME=antrader
BUILD_DIR=bin
CMD_DIR=cmd/server

all: build

build:
	@echo "Building $(APP_NAME)..."
	@cd backend && go build -o ../$(BUILD_DIR)/$(APP_NAME) ./$(CMD_DIR)

run:
	@echo "Running $(APP_NAME)..."
	@cd backend && go run ./$(CMD_DIR) -config configs/config.yaml

test:
	@echo "Running tests..."
	@cd backend && go test -v ./...

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)

# Local DB password; override to match docker-compose / .env (see .env.example).
DB_PASSWORD?=anttrader_local_db_only_not_for_production

migrate:
	@echo "Running migrations..."
	@PGPASSWORD=$(DB_PASSWORD) psql -U antuser -d antrader -h localhost -f backend/migrations/001_init.up.sql

deps:
	@echo "Installing dependencies..."
	@cd backend && go mod download
	@cd backend && go mod tidy

fmt:
	@echo "Formatting code..."
	@cd backend && go fmt ./...

lint:
	@echo "Linting code..."
	@cd backend && go vet ./...

docker-up:
	@echo "Starting Docker containers..."
	@docker compose up -d

docker-down:
	@echo "Stopping Docker containers..."
	@docker compose down

docker-build:
	@echo "Building Docker images..."
	@docker compose build

.PHONY: proto-tools proto check-lines verify verify-all check-secrets

proto-tools:
	@echo "Installing proto generation toolchain..."
	@cd tools/proto-gen && npm ci
	@mkdir -p tools/proto-gen/bin
	@# protoc-gen-connect-go@v1.19.1 requires Go >= 1.24 (see connect-go go.mod).
	@cd backend && GOBIN="$(CURDIR)/tools/proto-gen/bin" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.2
	@cd backend && GOBIN="$(CURDIR)/tools/proto-gen/bin" go install connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.19.1

proto:
	@echo "Generating protobuf code (Go + TS)..."
	@PATH="$(CURDIR)/tools/proto-gen/bin:$(CURDIR)/frontend/node_modules/.bin:$(CURDIR)/tools/proto-gen/node_modules/.bin:$$PATH" buf generate

check-lines:
	@echo "Checking file line limits..."
	@python3 scripts/check-file-lines.py

verify:
	@echo "Verifying repo (proto + line limits + go test)..."
	@$(MAKE) proto
	@$(MAKE) check-lines
	@cd backend && go test ./...

check-secrets:
	@echo "Checking for banned leaked secret literals..."
	@python3 scripts/check-leaked-secret-strings.py

# 与 .github/workflows/ci.yml 主路径对齐：backend 全量 go test（非 -short）、frontend lint+build、strategy-service compileall+pytest；不含 proto 全量重生成（见 CI proto-drift job）。
verify-all: check-lines check-secrets
	@python3 scripts/check-mainlayout-nav-i18n.py
	@echo "== backend (vet + go test，与 CI backend job 一致) =="
	@cd backend && go vet ./... && go test ./... -count=1
	@echo "== frontend (lint + build; 需已 npm ci 或存在 node_modules) =="
	@cd frontend && npm run lint && npm run build
	@echo "== strategy-service (compileall + pytest，与 CI strategy-service job 一致) =="
	@python3 -m compileall -q strategy-service/app
	@cd strategy-service && python3 -m pytest -q
