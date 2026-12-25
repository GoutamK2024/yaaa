AGENT   ?= coding
BIN_DIR ?= bin
COVERAGE_THRESHOLD ?= 95

.PHONY: lint build test test-integration test-integration-compactor run coverage coverage-report license-check notices

lint:
	@echo "==> Linting"
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt required for:"; echo "$$out"; exit 1; fi
	go vet ./...

build:
	@echo "==> Building agents into $(BIN_DIR)/"
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/coding ./coding
	go build -o $(BIN_DIR)/shopping ./shopping

test:
	@echo "==> Testing"
	go test ./...

test-integration:
	@echo "==> Running live LLM integration tests (requires SARVAM_API_KEY)"
	go test -tags=integration -v ./harness/compaction/classifier -run '^TestIntegration'

test-integration-compactor:
	@echo "==> Running live LLM compactor integration tests (requires COMPACTOR_INTEGRATION=1 and SARVAM_API_KEY)"
	COMPACTOR_INTEGRATION=1 go test -v ./coding -run '^TestCompactorIntegration'

run:
	@echo "==> Running $(AGENT)"
	go run ./$(AGENT)

coverage:
	@echo "==> Running tests with coverage (main packages only)"
	go test -coverprofile=coverage.out -covermode=atomic ./harness/chat/... ./harness/llm/... ./harness/ui/...
	@echo "==> Checking coverage threshold ($(COVERAGE_THRESHOLD)%)"
	@go tool cover -func=coverage.out | grep -v "main.go" | grep -v "execute" | awk 'END { if ($$NF ~ /[0-9]+\.[0-9]+%/) { gsub(/%/, "", $$NF); if ($$NF+0 < $(COVERAGE_THRESHOLD)) { print "Coverage below threshold: " $$NF "%"; exit 1 } else { print "Coverage OK: " $$NF "%" } } }'

coverage-report:
	@echo "==> Coverage report"
	@go tool cover -func=coverage.out | grep -v "main.go" | grep -v "execute"

license-check:
	@echo "==> Checking dependency licenses"
	go tool go-licenses check ./... \
		--allowed_licenses=MIT,BSD-3-Clause,Apache-2.0,ISC,BSD-2-Clause \
		--ignore=ai_agent --ignore=ai_agent/harness --ignore=ai_agent/harness/chat \
		--ignore=ai_agent/harness/llm --ignore=ai_agent/harness/tools --ignore=ai_agent/coding \
		--ignore=ai_agent/shopping

notices:
	@echo "==> Regenerating THIRD-PARTY-NOTICES.md"
	go tool go-licenses save ./... \
		--ignore=ai_agent --ignore=ai_agent/harness --ignore=ai_agent/harness/chat \
		--ignore=ai_agent/harness/llm --ignore=ai_agent/harness/tools --ignore=ai_agent/coding \
		--ignore=ai_agent/shopping \
		--save_path=/tmp/licenses --force
	@echo "Run the aggregation script to update THIRD-PARTY-NOTICES.md"
