# Short commands for starting the stack and checking the Go code.
COMPOSE ?= docker compose

.PHONY: up down logs ps test check fmt

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

test:
	go test ./...

check: test
	go vet ./...

fmt:
	gofmt -w $$(find cmd internal pkg -name '*.go' -type f)