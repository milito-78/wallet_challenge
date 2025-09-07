# Wallet Service

A Go service providing wallet operations (credit, balance, transactions, withdraw) with REST APIs, Swagger documentation, Prometheus metrics, and structured logging.

## Technologies
- Go: Echo v4 (web), Cobra (CLI)
- Swagger: swaggo/echo-swagger, swag
- MySQL: go-sql-driver/mysql, migrations
- Redis: go-redis v9
- RabbitMQ: go-rabbitmq
- Prometheus: client_golang, echoprometheus
- Sentry: sentry-go
- Logging: slog
- Vendoring: go mod vendor

## Run
- Local HTTP server: make run_app
- Build binary: make build (outputs to bin/wallet)
- Docker compose (app + stack): make docker_build && make docker_up_background

## Swagger
- URL: http://localhost:8080/swagger/index.html
- Base path: /v1
- Regenerate docs after annotation changes:
  - go install github.com/swaggo/swag/cmd/swag@latest
  - swag init -g cmd/main.go -o docs --parseDependency --parseInternal

## Makefile targets
- init: Create .env and .env.docker from examples; run tidy and vendor
- build: Build the service into bin/wallet
- run_app: Run HTTP server (cmd http-server)
- migration_up: Apply DB migrations (cmd migrate --up)
- migration_down: Rollback DB migrations (cmd migrate --down)
- run_listener: Run queue consumer
- tidy: go mod tidy
- vendor: go mod vendor
- clean: Clean build cache and bin/
- fmt: go fmt ./...
- vet: go vet ./...
- lint-prepare: Install staticcheck
- lint: Run staticcheck
- docker_build: docker compose build using .env.docker
- docker_up: docker compose up (foreground)
- docker_up_background: docker compose up -d
- docker_down: docker compose down
- docker_down_rm: docker compose down -v (remove volumes)
- docker_restart: Down then up in background
- mysql_up/mysql_down: Start/stop MySQL compose
- rabbitmq_up/rabbitmq_down: Start/stop RabbitMQ compose
