BIN_DIR ?= $(HOME)/.local/bin
BIN     := $(BIN_DIR)/vipps
VERSION := $(shell git describe --tags --always 2>/dev/null || echo dev)
LDFLAGS := -X github.com/happenings-dk/vippsmobilepay-cli/internal/cli.version=$(VERSION)
PKG     := ./cmd/vipps

.PHONY: all build install install-skill uninstall test vet tidy clean

all: build

build: ## Build the vipps binary into ./vipps
	go build -ldflags "$(LDFLAGS)" -o vipps $(PKG)

install: ## Build vipps to $(BIN_DIR) and install the skill to all coding agents
	@mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN) $(PKG)
	@echo "installed $(BIN)"
	@$(BIN) skill install

install-skill: build ## (Re)install just the skill to all coding agents
	@./vipps skill install

uninstall: ## Remove the skill from all agents and delete the binary
	@$(BIN) skill uninstall 2>/dev/null || true
	@rm -f $(BIN) vipps

test: ## Run tests
	go test -race ./...

vet: ## go vet
	go vet ./...

tidy: ## go mod tidy
	go mod tidy

clean: ## Remove build artifacts
	@rm -f vipps
