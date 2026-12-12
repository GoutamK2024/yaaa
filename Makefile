BINARY  ?= ai_agent
BIN_DIR ?= bin
COVERAGE_THRESHOLD ?= 95

.PHONY: lint build test run coverage coverage-report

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

coverage:
	@echo "==> Running tests with coverage"
	go test -coverprofile=coverage.out -covermode=atomic ./harness/... ./harness/llm ./harness/tools ./tool/...
	@echo "==> Checking coverage threshold ($(COVERAGE_THRESHOLD)%)"
	@go tool cover -func=coverage.out | grep -v "main.go" | grep -v "execute" | awk 'END { if ($$NF ~ /[0-9]+\.[0-9]+%/) { gsub(/%/, "", $$NF); if ($$NF+0 < $(COVERAGE_THRESHOLD)) { print "Coverage below threshold: " $$NF "%"; exit 1 } else { print "Coverage OK: " $$NF "%" } } }'

coverage-report:
	@echo "==> Coverage report"
	@go tool cover -func=coverage.out | grep -v "main.go" | grep -v "execute"
