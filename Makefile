SHELL := /bin/bash

BINARY_DAEMON := proc-resurrector
BINARY_CTL    := resurrectorctl
BUILD_DIR     := bin

GO      ?= go
GOFLAGS ?=

MODULE := github.com/proc-resurrector/proc-resurrector

VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GIT_SHA    ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X $(MODULE)/internal/version.Version=$(VERSION) \
           -X $(MODULE)/internal/version.GitSHA=$(GIT_SHA) \
           -X $(MODULE)/internal/version.BuildDate=$(BUILD_DATE)

.PHONY: all build test lint schema-check fixtures bootstrap clean help

all: build

build: $(BUILD_DIR)/$(BINARY_DAEMON) $(BUILD_DIR)/$(BINARY_CTL)

$(BUILD_DIR):
	mkdir -p $@

$(BUILD_DIR)/$(BINARY_DAEMON): | $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $@ ./cmd/$(BINARY_DAEMON)

$(BUILD_DIR)/$(BINARY_CTL): | $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $@ ./cmd/$(BINARY_CTL)

test:
	$(GO) test ./...

lint:
	golangci-lint run ./...

schema-check:
	@echo "schema-check: not implemented yet (planned for Phase 10)"

fixtures:
	@echo "fixtures: not implemented yet (planned for Phase 3)"

bootstrap:
	$(GO) mod tidy
	$(GO) mod download

clean:
	rm -rf $(BUILD_DIR)

help:
	@echo "Targets:"
	@echo "  build         build both binaries into $(BUILD_DIR)/"
	@echo "  test          run all unit tests"
	@echo "  lint          run golangci-lint"
	@echo "  schema-check  validate golden manifest against JSON schema (Phase 10)"
	@echo "  fixtures      generate test fixtures (Phase 3)"
	@echo "  bootstrap     go mod tidy + download (first-time setup)"
	@echo "  clean         remove $(BUILD_DIR)/"
