# Local quality gate. There is no CI on pushes: `make check` before every commit,
# and the pre-commit hook (.githooks/pre-commit) runs it. The one exception is a
# release: .github/workflows/release.yml runs the same gate on a v* tag before
# GoReleaser publishes.

GO ?= go
GORELEASER ?= goreleaser
BIN := atm
UNFORMATTED := $(shell gofmt -l .)

# The build identity: a tag is the version, so a tree that is not exactly a clean tag reports the
# dev version and cannot claim a release. The linker strips the v the tag carries.
MODULE := $(shell $(GO) list -m)
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null)
# A dirty tree prints <tag>-dirty, which is not a release: scripts/version.sh maps both it and a
# missing tag to the dev default, and strips the v when HEAD is exactly a clean tag.
VERSION := $(shell sh ./scripts/version.sh)
DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(MODULE)/internal/version.Version=$(VERSION) \
           -X $(MODULE)/internal/version.Commit=$(COMMIT) \
           -X $(MODULE)/internal/version.Date=$(DATE)

.PHONY: help build install test test-race lint fmt check tasks-check install-hooks clean \
        release-check release-snapshot

help:
	@echo "make build          build ./atm with the version, commit and build date"
	@echo "make install        go install ./cmd/atm with the same identity"
	@echo "make test           go test ./..."
	@echo "make test-race      go test -race ./..."
	@echo "make lint           gofmt -l . (must be empty) + go vet ./..."
	@echo "make fmt            format the tree"
	@echo "make check          lint + test-race + tasks-check -- the pre-commit gate"
	@echo "make tasks-check    atm check: validate this repository's own .tasks"
	@echo "make release-check  validate .goreleaser.yaml (needs GoReleaser v2.20)"
	@echo "make release-snapshot  build the release artifacts into dist/ (needs GoReleaser v2.20)"
	@echo "make install-hooks  point git at .githooks (core.hooksPath)"

build:
	$(GO) build -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/atm

install:
	$(GO) install -ldflags "$(LDFLAGS)" ./cmd/atm

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

lint:
	$(GO) vet ./...
	@test -z "$(UNFORMATTED)" || { echo "gofmt needed:"; echo "$(UNFORMATTED)"; exit 1; }

fmt:
	$(GO) fmt ./...

check: lint test-race tasks-check

tasks-check:
	$(GO) run ./cmd/atm --dir .tasks check

install-hooks:
	git config core.hooksPath .githooks
	@echo "git hooks: .githooks (pre-commit runs make check)"

release-check:
	$(GORELEASER) check

release-snapshot:
	$(GORELEASER) release --snapshot --clean

clean:
	rm -f $(BIN)
	rm -rf dist
