# Developer entry points. Run `make help` for the list.
GO_MODULES := pkg $(wildcard services/*)
GO_SERVICES := $(notdir $(wildcard services/*))
GO_SERVICES := $(filter-out vision,$(GO_SERVICES))

.PHONY: help hooks up up-full up-monitoring down generate lint test test-short cover build images security validate-facturx

help: ## Show targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

hooks: ## Install git hooks (lefthook)
	go tool lefthook install

up: ## Start local infrastructure
	docker compose up -d

up-full: ## Start infrastructure + Keycloak + OpenSearch
	docker compose --profile keycloak --profile search up -d

up-monitoring: ## Start Grafana, Prometheus, Loki, Tempo, Alertmanager, Alloy (Grafana on :3001)
	docker compose --profile monitoring up -d

down: ## Stop local infrastructure
	docker compose --profile apps --profile monitoring --profile keycloak --profile search --profile signing down

generate: ## Generate code from proto definitions
	go tool buf lint && go tool buf generate

lint: ## Lint Go modules and the web app
	@for m in $(GO_MODULES); do [ -f $$m/go.mod ] || continue; echo "lint $$m"; (cd $$m && go tool golangci-lint run --config $(CURDIR)/.golangci.yml ./...) || exit 1; done
	cd web && pnpm lint && pnpm typecheck

test: ## Run all tests, integration included (needs Docker)
	@for m in $(GO_MODULES); do [ -f $$m/go.mod ] || continue; (cd $$m && go test -cover ./...) || exit 1; done
	cd web && pnpm test

test-short: ## Run unit tests only
	@for m in $(GO_MODULES); do [ -f $$m/go.mod ] || continue; (cd $$m && go test -short ./...) || exit 1; done

cover: ## Print total Go coverage per module
	@for m in $(GO_MODULES); do [ -f $$m/go.mod ] || continue; (cd $$m && go test -coverprofile=coverage.out ./... >/dev/null && printf "%-20s " $$m && go tool cover -func=coverage.out | tail -1 | awk '{print $$3}'); done

validate-facturx: ## Validate sample Factur-X invoices with veraPDF and Mustang (Docker)
	cd services/finance && go test -tags validation -count=1 -run TestFacturXValidation -v ./internal/invoice/

build: ## Build every Go service binary into bin/
	@for s in $(GO_SERVICES); do [ -d services/$$s/cmd/$$s ] || continue; CGO_ENABLED=0 go build -tags nodynamic -trimpath -o bin/$$s ./services/$$s/cmd/$$s || exit 1; done

images: ## Build Docker images locally (not pushed)
	@for s in $(GO_SERVICES); do [ -d services/$$s/cmd/$$s ] || continue; docker build -q -f services/Dockerfile --build-arg SERVICE=$$s -t atelier/$$s:dev . || exit 1; done
	docker build -q -t atelier/web:dev web

security: ## Release-time security scans (heavy)
	@for m in $(GO_MODULES); do [ -f $$m/go.mod ] || continue; (cd $$m && go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./... && go run github.com/securego/gosec/v2/cmd/gosec@v2.31.0 -quiet ./...) || exit 1; done
	@command -v trivy >/dev/null && trivy fs --scanners vuln,secret,misconfig . || echo "trivy not installed, skipped"
	@command -v semgrep >/dev/null && semgrep scan --config auto --error . || echo "semgrep not installed, skipped"
