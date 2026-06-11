.PHONY: build test test-harness-coverage test-backend-coverage lint lint-go lint-web lint-backend node-install require-pnpm fmt tidy ci lint-harness lint-frontend-arch fix-harness backend-up backend-down backend-logs backend-ps

PNPM := $(shell if command -v pnpm >/dev/null 2>&1; then echo "pnpm"; elif command -v corepack >/dev/null 2>&1; then echo "corepack pnpm"; fi)
WEB_DIR := apps/hub-web
BACKEND_DIR := packages/backend

build:
	go build ./...

test: test-harness-coverage
	go test ./...

test-harness-coverage:
	@coverage_profile=$$(mktemp); \
	go test ./packages/harness-linter/internal/harnesslint -covermode=atomic -coverprofile="$$coverage_profile" || { \
		rm -f "$$coverage_profile"; \
		exit 1; \
	}; \
	coverage_total=$$(go tool cover -func="$$coverage_profile" | tee /dev/stderr | sed -n 's/^total:.*statements)[[:space:]]*//p'); \
	rm -f "$$coverage_profile"; \
	if [ "$$coverage_total" != "100.0%" ]; then \
		echo "ERROR: harnesslint unit-test coverage must be 100.0%, got $$coverage_total" >&2; \
		exit 1; \
	fi

test-backend-coverage: node-install
	$(PNPM) --dir "$(BACKEND_DIR)" run test:coverage

require-pnpm:
	@if [ -z "$(PNPM)" ]; then \
		echo "ERROR: pnpm is not available. Install pnpm (https://pnpm.io/installation) or enable corepack." >&2; \
		exit 1; \
	fi

node-install: require-pnpm
	@if [ ! -d "$(WEB_DIR)/node_modules" ] || [ ! -d "$(BACKEND_DIR)/node_modules" ]; then \
		echo "Installing JS/TS workspace dependencies via pnpm..."; \
		$(PNPM) install --frozen-lockfile; \
	fi

lint-go:
	golangci-lint run ./...
	go run ./packages/harness-linter/cmd/harnesslint

lint-web: node-install
	$(PNPM) --dir "$(WEB_DIR)" run lint
	$(PNPM) --dir "$(WEB_DIR)" run typecheck
	$(PNPM) --dir "$(WEB_DIR)" run lint:steiger

lint-backend: node-install
	$(PNPM) --dir "$(BACKEND_DIR)" run typecheck
	$(PNPM) --dir "$(BACKEND_DIR)" run lint

lint: lint-go lint-web lint-backend

lint-harness:
	go run ./packages/harness-linter/cmd/harnesslint

lint-frontend-arch: node-install
	@if [ ! -f "$(WEB_DIR)/steiger.config.ts" ]; then \
		echo "ERROR: $(WEB_DIR)/steiger.config.ts is missing." >&2; \
		exit 1; \
	fi
	$(PNPM) --dir "$(WEB_DIR)" run lint:steiger

fix-harness:
	go run ./packages/harness-linter/cmd/harnessfix

fmt:
	gofmt -w .

tidy:
	go mod tidy

ci: fmt lint test build

backend-up:
	docker compose -f docker-compose.backend.yml up -d

backend-down:
	docker compose -f docker-compose.backend.yml down

backend-logs:
	docker compose -f docker-compose.backend.yml logs -f

backend-ps:
	docker compose -f docker-compose.backend.yml ps
