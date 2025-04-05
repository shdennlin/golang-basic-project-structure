VERSION=latest
GO ?= go
GO_VERSION=1.24
PROJECT=redemption-backend
COMPOSE_FILE=deployments/production/docker-compose.yaml
TEST_COMPOSE_FILE=deployments/test/docker-compose.yaml
DOCKER_BUILD_PROGRESS=auto
CONFIG_FILE=$(PWD)/config/config.yaml

.PHONY: help
help:		## Show this help.
	@sed \
		-e '/^[a-zA-Z0-9_\-]*:.*##/!d' \
		-e 's/:.*##\s*/:/' \
		-e 's/^\(.\+\):\(.*\)/$(shell tput setaf 6)\1$(shell tput sgr0):\2/' \
		$(MAKEFILE_LIST) | column -c2 -t -s :

.PHONY: build
build:		## build app
	DOCKER_BUILDKIT=1 docker compose --progress=$(DOCKER_BUILD_PROGRESS) -f $(COMPOSE_FILE) build

.PHONY: run
run:		## run app
	@test $${GRPC_SERVER?Please set environment variable "GRPC_SERVER"}
	docker compose -p $(PROJECT) -f $(COMPOSE_FILE) up -d

.PHONY: down
down:		## down app
	docker compose -p $(PROJECT) -f $(COMPOSE_FILE) down

.PHONY: dev
dev: 		## Run Infra and use air to run backend
	$(MAKE) run-infra
	@hash air > /dev/null 2>&1; if [ $$? -ne 0 ]; then \
		echo "Installing air command..."; \
		$(GO) install github.com/air-verse/air@latest; \
	fi
	mkdir -p tmp
	air


.PHONY: run-infra
run-infra:
	docker compose -p $(PROJECT) -f $(TEST_COMPOSE_FILE) up -d --build

.PHONY: down-infra
down-infra:	## dwon only infra
	docker compose -p $(PROJECT) -f $(TEST_COMPOSE_FILE) down

.PHONY: test
test:	## make test
	go test -race ./...

.PHONY: di
di:		## wire gen
	@hash wire > /dev/null 2>&1; if [ $$? -ne 0 ]; then \
		echo "Installing wire command..."; \
		$(GO) install github.com/google/wire/cmd/wire@latest; \
	fi
	@wire gen ./internal/injector

.PHONY: migration
migration: ## DB migration
	$(GO) run ./scripts/db_migration/main.go

.PHOYH: tidy
tidy:	## go mod tidy
	go mod tidy -v -go=$(GO_VERSION) -compat=$(GO_VERSION)

clean:
	go clean -cache
