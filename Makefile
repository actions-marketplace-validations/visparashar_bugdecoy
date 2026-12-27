# Common development tasks. Run `make help` for the list.

BINARY  := bugdecoy
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/visparashar/bugdecoy/internal/meta.Version=$(VERSION)

.PHONY: help build test cover lint vuln docs fmt demo self-check clean

help: ## Show this help
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

build: ## Build the binary
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/bugdecoy

test: ## Run the unit and integration tests with the race detector
	go test -race ./...

cover: ## Show test coverage per package
	go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1

lint: ## Run golangci-lint
	golangci-lint run ./...

vuln: ## Look for known vulnerabilities in Go and the modules used
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

docs: ## Check the links inside the docs and the site, and action.yml
	scripts/check-docs.py
	scripts/check-action.py

fmt: ## Format the code
	gofmt -s -w .

demo: build ## Run every example end to end (needs each language's toolchain)
	@for ex in go rust python typescript java-maven java-gradle; do \
		echo "== $$ex"; BUGDECOY=$(CURDIR)/$(BINARY) scripts/demo.sh $$ex || exit 1; \
	done

self-check: build ## Mutation-test this tool's own Go code with itself (needs gremlins)
	scripts/self-check.sh

clean: ## Remove build output
	rm -rf $(BINARY) dist coverage.out .bugdecoy
