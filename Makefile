GO ?= go
# Derive gofmt from the selected Go toolchain so formatting and linting use the
# same Go version as builds and tests. Override GO to select another toolchain;
# only override GOFMT explicitly together with a matching GO.
GOFMT ?= $(shell $(GO) env GOROOT)/bin/gofmt

BIN_DIR := bin
BIN := $(BIN_DIR)/toc

.DEFAULT_GOAL := check

# Shared Go source scope for fmt and lint: all repository .go files except
# hidden/underscore directories and files, vendor, and testdata fixtures.
# This mirrors the go tool's ./... package discovery and intentionally keeps
# future Go fixtures in testdata or hidden directories out of fmt and lint.
GO_FILES_FIND = find . -mindepth 1 \
	\( -type d \( -name '.*' -o -name '_*' -o -name testdata -o -name vendor \) -prune \) \
	-o \( -type f -name '*.go' ! -name '.*' ! -name '_*' \)

.PHONY: fmt mod-check lint lint-workflows test build check

fmt:
	@$(GO_FILES_FIND) -exec $(GOFMT) -w {} +

mod-check:
	$(GO) mod tidy -diff

lint:
	@unformatted="$$($(GO_FILES_FIND) -exec $(GOFMT) -l {} +)" || exit $$?; \
	if [ -n "$$unformatted" ]; then \
		echo "The following Go files are not formatted:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	$(GO) vet ./...

lint-workflows:
	$(GO) tool actionlint

test:
	$(GO) test -race ./...

build:
	$(GO) build -o $(BIN) ./cmd/toc

check: mod-check lint lint-workflows test build
