APP_NAME=wallet-go
CMD_DIR=./cmd/api
BINARY=./bin/$(APP_NAME)
GOFILES=$(shell find . -type f -name '*.go' | grep -v '^./bin/' | grep -v '^./vendor/')
RUN_ARGS?=
PIDFILE=./run.pid
LOGFILE=./run.log

.PHONY: help build run run-bg status stop test fmt vet lint clean deps compose-up compose-down docker-build

help:
	@echo "Usage: make [target] [RUN_ARGS='args']"
	@echo "Available targets:"
	@echo "  build         Build the API binary"
	@echo "  run           Run the API binary (builds first)"
	@echo "  test          Run all Go tests"
	@echo "  fmt           Format all Go files"
	@echo "  vet           Run go vet against the module"
	@echo "  lint          Run fmt and vet"
	@echo "  deps          Verify module dependencies"
	@echo "  clean         Remove build artifacts"
	@echo "  docker-build  Build Docker Compose services"
	@echo "  compose-up    Start Docker Compose services"
	@echo "  compose-down  Stop Docker Compose services"

build: deps
	@echo "Building $(APP_NAME)"
	@mkdir -p $(dir $(BINARY))
	@go build -o $(BINARY) $(CMD_DIR)

run: build
	@echo "Running $(APP_NAME)"
	@$(BINARY) $(RUN_ARGS)

run-bg: build
	@echo "Starting $(APP_NAME) in background"
	@mkdir -p $(dir $(BINARY))
	@nohup $(BINARY) $(RUN_ARGS) > $(LOGFILE) 2>&1 &
	@echo $$! > $(PIDFILE)
	@sleep 0.2
	@echo "Started, pid=$$(cat $(PIDFILE)) (log: $(LOGFILE))"

status:
	@if [ -f $(PIDFILE) ]; then \
		pid=$$(cat $(PIDFILE)); \
		if kill -0 $$pid >/dev/null 2>&1; then echo "running (pid $$pid)"; else echo "stale pidfile"; fi; \
	else echo "not running"; fi

stop:
	@if [ -f $(PIDFILE) ]; then \
		pid=$$(cat $(PIDFILE)); \
		echo "Stopping pid $$pid"; \
		kill $$pid || true; \
		rm -f $(PIDFILE); \
	else echo "no pidfile"; fi

test:
	@echo "Running Go tests"
	@go test ./...

fmt:
	@echo "Formatting Go source files"
	@go fmt ./...

vet:
	@echo "Running go vet"
	@go vet ./...

lint: fmt vet
	@echo "Lint complete"

docker-build:
	@echo "Building Docker Compose services"
	@docker compose build

deps:
	@echo "Tidying module dependencies"
	@go mod tidy
	@go mod verify

clean:
	@echo "Cleaning build artifacts"
	@rm -rf ./bin

compose-up:
	@echo "Starting Docker Compose services"
	@docker compose up -d

compose-down:
	@echo "Stopping Docker Compose services"
	@docker compose down
