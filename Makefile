BINARY  ?= ai_agent
BIN_DIR ?= bin

.PHONY: lint build test run

lint:
	@echo "==> Linting"
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt required for:"; echo "$$out"; exit 1; fi
	go vet ./...

build:
	@echo "==> Building $(BIN_DIR)/$(BINARY)"
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) .

test:
	@echo "==> Testing"
	go test ./...

run:
	@echo "==> Running"
	go run .
