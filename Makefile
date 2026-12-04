# Local quality gate. There is no CI server: `make check` before every commit.
# The pre-commit hook (.githooks/pre-commit) runs it.

GO ?= go
BIN := atm
UNFORMATTED := $(shell gofmt -l .)

.PHONY: help build install test test-race lint fmt check install-hooks clean

help:
	@echo "make build          build ./atm"
	@echo "make install        go install ./cmd/atm"
	@echo "make test           go test ./..."
	@echo "make test-race      go test -race ./..."
	@echo "make lint           gofmt -l . (must be empty) + go vet ./..."
	@echo "make fmt            format the tree"
	@echo "make check          lint + test-race -- the pre-commit gate"
	@echo "make install-hooks  point git at .githooks (core.hooksPath)"

build:
	$(GO) build -o $(BIN) ./cmd/atm

install:
	$(GO) install ./cmd/atm

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

lint:
	$(GO) vet ./...
	@test -z "$(UNFORMATTED)" || { echo "gofmt needed:"; echo "$(UNFORMATTED)"; exit 1; }

fmt:
	$(GO) fmt ./...

check: lint test-race

install-hooks:
	git config core.hooksPath .githooks
	@echo "git hooks: .githooks (pre-commit runs make check)"

clean:
	rm -f $(BIN)
