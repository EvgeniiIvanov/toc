GO ?= go
BIN_DIR := bin
BIN := $(BIN_DIR)/toc

.PHONY: fmt lint test build check

fmt:
	$(GO) fmt ./...

lint:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "The following Go files are not formatted:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	$(GO) vet ./...

test:
	$(GO) test -race ./...

build:
	$(GO) build -o $(BIN) ./cmd/toc

check: lint test build
