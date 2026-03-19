.PHONY: deps build run test coverage up down logs sabotage reset-sabotage health external help

################################################################################
#### local dev #################################################################
################################################################################

deps: ## Download and tidy Go dependencies (go mod tidy)
	go mod tidy

build: ## Compile the server and output binary to bin/server
	go build -o bin/server ./cmd/

run: deps ## Run the server locally (without Docker)
	go run ./cmd/

test: ## Run unit tests with race detector
	go test -race ./internal/...

coverage: ## Generate test coverage report (HTML at coverage.html)
	go test -coverprofile=coverage.out ./internal/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Report generated at coverage.html"

################################################################################
#### docker compose ############################################################
################################################################################

up: ## Start all services via Docker Compose (build + detached)
	docker-compose up --build -d

down: ## Stop and remove Docker Compose containers
	docker-compose down

logs: ## Stream live logs from the app container
	docker-compose logs -f app

################################################################################
#### endpoints #################################################################
################################################################################

BASE_URL ?= http://localhost:3000

health: ## Call GET /health and display formatted response (BASE_URL=...)
	curl -s $(BASE_URL)/health | jq .

external: ## Call GET /api/external and display formatted response (BASE_URL=...)
	curl -s $(BASE_URL)/api/external | jq .

CODE ?= 500
sabotage: ## Force a status code on the external API. Ex: make sabotage CODE=500
	curl -s -X POST "$(BASE_URL)/sabotage?code=$(CODE)" | jq .

reset-sabotage: ## Remove sabotage and restore normal external API behavior
	curl -s -X POST "$(BASE_URL)/sabotage?code=0" | jq .

load: ## Send 50 requests to /api/external to generate metrics data
	for i in $$(seq 1 50); do curl -s $(BASE_URL)/api/external > /dev/null; done
	@echo "50 requests sent."

################################################################################
#### help ######################################################################
################################################################################

help: ## List all available commands with their descriptions
	@grep -E '^[a-zA-Z_-]+:.*##' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*##"}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'
