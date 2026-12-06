# Development tasks for go-vatsim-data-parser.

GO            ?= go
GOLANGCI_LINT ?= golangci-lint
PKGS          ?= ./...
LIBPKGS       ?= ./internal/... ./vatsim ./vnas
FUZZTIME      ?= 30s
BENCHTIME     ?= 1s
COVERAGE      ?= coverage.out

.DEFAULT_GOAL := help

.PHONY: help build test test-race cover bench fmt fmt-check vet lint check live \
        fuzz fuzz-slurper fuzz-feed fuzz-vnas tidy clean

help: ## List available targets
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z0-9_-]+:.*?## / {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Compile every package
	$(GO) build $(PKGS)

test: ## Run the hermetic test suite
	$(GO) test $(PKGS)

test-race: ## Run the test suite under the race detector
	$(GO) test -race -shuffle=on -count=1 $(PKGS)

cover: ## Write coverage.out for the library packages and print the total
	$(GO) test -coverprofile=$(COVERAGE) $(LIBPKGS)
	@$(GO) tool cover -func=$(COVERAGE) | tail -n 1

bench: ## Run the decode benchmarks with allocation reporting
	$(GO) test -run=^$$ -bench . -benchmem -benchtime=$(BENCHTIME) ./vatsim ./vnas

fmt: ## Rewrite files with gofmt
	gofmt -l -w .

fmt-check: ## Fail when a file is not gofmt-clean
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt needed for:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet: ## Run go vet
	$(GO) vet $(PKGS)

lint: ## Run golangci-lint using .golangci.yml
	$(GOLANGCI_LINT) run $(PKGS)

check: fmt-check vet lint test-race ## Run everything CI runs on a pull request

live: ## Run the live API tests; requires network access
	VATSIM_LIVE_TEST=1 $(GO) test -run TestLive -count=1 ./vatsim ./vnas

fuzz: fuzz-slurper fuzz-feed fuzz-vnas ## Fuzz every target for FUZZTIME

fuzz-slurper: ## Fuzz the slurper CSV parser
	$(GO) test -run=^$$ -fuzz=FuzzParseSlurperUser -fuzztime=$(FUZZTIME) ./vatsim

fuzz-feed: ## Fuzz the VATSIM data feed decoder
	$(GO) test -run=^$$ -fuzz=FuzzFeedDecode -fuzztime=$(FUZZTIME) ./vatsim

fuzz-vnas: ## Fuzz the vNAS feed decoder
	$(GO) test -run=^$$ -fuzz=FuzzControllerFeedDecode -fuzztime=$(FUZZTIME) ./vnas

tidy: ## Sync go.mod and go.sum
	$(GO) mod tidy

clean: ## Remove coverage output and the test and fuzz caches
	rm -f $(COVERAGE)
	$(GO) clean -testcache -fuzzcache
