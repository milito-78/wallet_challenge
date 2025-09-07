BINARY=bin/
QUEUE=default

.PHONY: init tidy vendor

init: tidy vendor
	@if [ -f .env ]; then \
		echo ".env file exists"; \
	else \
		cp .env.example .env && echo ".env file created from .env.example"; \
	fi
	@if [ -f .env.docker ]; then \
		echo ".env.docker file exists"; \
	else \
		cp .env.docker.example .env.docker && echo ".env.docker file created from .env.docker.example"; \
	fi

build:
	go build -o ${BINARY}wallet ./cmd

run_listener:
	go run ./cmd listener --queue=${QUEUE}

run_app:
	go run ./cmd http-server

migration_up:
	go run ./cmd migrate --up

migration_down:
	go run ./cmd migrate --down

tidy:
	go mod tidy

vendor:
	go mod vendor

create-enums:
	go-enum -f "./domains/enums/*.go"

clean:
	go clean
	rm -rf bin/

fmt:
	go fmt ./...

vet:
	go vet ./...

lint-prepare:
	go install honnef.co/go/tools/cmd/staticcheck@latest

lint:
	staticcheck ./...

docker_down:
	docker compose down

docker_restart:
	$(MAKE) docker_down && $(MAKE) docker_run

docker_down_rm:
	$(MAKE) docker_down -v

docker_build:
	docker compose --env-file .env.docker build

docker_up:
	docker compose --env-file .env.docker up

docker_up_background:
	docker compose --env-file .env.docker up -d
