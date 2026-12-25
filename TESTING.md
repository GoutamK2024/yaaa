# Testing Guidelines

## Unit Testing Principles

- Don't mock unless absolutely necessary. Only mock external dependencies that cannot be tested directly (e.g. UI, network). Prefer real objects for internal code.
- Use asserts from `github.com/stretchr/testify/assert` (and `require` where a failure should stop the test) instead of manual `if` checks.
- Each unit test case should test BEHAVIOUR, not implementation details.
- Make unit tests readable, almost like plain English.
- Use small helper functions that create default objects. When testing a specific feature, build the default object and override only the necessary values, or add a small focused helper.
- Keep the test case function focused on only the important parts being tested. Hide non-important setup in smaller helper functions.
- Avoid too many asserts/require/NoError in a single test. Too many assertions usually means the test is validating too many things. Split it into separate test cases, each validating one behaviour.

## AAA Strategy (Arrange-Act-Assert)

Structure each test case in three clear phases (Arrange, Act, Assert):

```go
func TestRegistry_ReturnsToolByName(t *testing.T) {
	r := registryWithTool(t, "echo")
	got, _ := r.Get("echo")
	assert.Equal(t, "echo", got.Name())
}
```

- **Arrange** — Set up test data, create objects, configure mocks/helpers. Use semantic helper functions (`emptyRegistry`, `registryWithTool`, `originalTool`).
- **Act** — Execute the single behaviour under test (one method call).
- **Assert** — Verify the outcome with a single meaningful assertion per test.

### Enforcement
- Each test function MUST have exactly one Act phase (one behaviour)
- Assert phase should contain one primary assertion (supplementary `require` for preconditions is acceptable in Arrange)
- If you find multiple assertions, split into separate test cases

## Test File Organization

- Place all helper functions (test data builders, response creators, request constructors, etc.) at the end of the test file, after all test functions.
- This keeps test functions at the top for easy scanning of test coverage.

## Test Data Visibility

- Important test inputs and expected values must be visible in the test (Arrange/Act/Assert), not hidden inside helpers.
- Helpers may provide defaults only for irrelevant fields. Any value that affects behavior or is asserted must be passed as an argument or set explicitly at the call site.
- Prefer explicit args/builders over opaque fixtures (e.g. `plainTextResponse("Hello! How can I help?")`, `toolDesc("get_weather", ...)`, `historyRequest(userText, toolCallID, toolName, args, toolResult)`), or `DefaultX().WithY(y)` when many defaults exist.
- A test should be readable without jumping to helper definitions to understand what is being asserted.
## Integration Tests

Ordinary tests (`go test ./...` or `make test`) use fake LLM providers and do not call external APIs.

Live LLM classifier tests live in `harness/compaction/classifier/integration_test.go` and are gated by the `integration` build tag. They read `SARVAM_API_KEY` from the environment and skip when it is unset. Optionally set `SARVAM_MODEL` to override the default model (`sarvam-105b`).

```bash
set -a; source coding/.env; set +a
go test -tags=integration -v ./harness/compaction/classifier -run '^TestIntegration'
```

or:

```bash
make test-integration
```

Live LLM compactor tests live in `coding/compactor_integration_test.go`. They are gated by `COMPACTOR_INTEGRATION=1` so ordinary test runs skip them without consuming credits. They also require `SARVAM_API_KEY` and optionally read `SARVAM_MODEL` (default `sarvam-105b`). Each test logs API prompt/completion tokens for cost diagnostics, separately from estimated source-context and compacted-context token counts and their estimated compression ratio. The context-token ratio is a character-based estimate, not API prompt-token usage. Diagnostics also include rough keyword hits/misses, which are only indicators and do not prove semantic retention or status; stability scenarios additionally evaluate status-aware expectations, absence checks, procedure ordering, unsupported information, and duplicates. Failures include the existing context, new messages, and compacted output.

A successful `make test` or `go test ./...` does not validate the live integration suite because those tests are skipped unless the live environment is configured. Use verbose live-test output to distinguish `PASS`, `SKIP`, and `FAIL`, and run the live command below to validate against Sarvam.

Stability tests in `coding/compactor_stability_integration_test.go` explicitly request a higher `8192`-token completion limit through `sarvam.WithMaxTokens`; this test configuration is separate from the production Sarvam default of `4096`, and metrics record the effective limit. Set `COMPACTOR_COMPREHENSIVE_STABILITY=1` to include the gated comprehensive scenarios.

The original regression and incremental stability fixtures changed billing from PostgreSQL to MySQL while still requiring the existing local-run “start PostgreSQL” procedure to remain active. That expectation was invalid: a database migration can invalidate or supersede a dependent procedure, so preserving it unchanged is not evidence of correctness. The fixtures now cover separate outcomes: database migration may remove, update, or mark the dependent procedure obsolete without inventing unstated replacement steps; a scoped migration must preserve an unrelated service's procedure.

```bash
set -a; source coding/.env; set +a
COMPACTOR_INTEGRATION=1 go test -v ./coding -run '^TestCompactorIntegration'
```

or:

```bash
set -a; source coding/.env; set +a
make test-integration-compactor
```

Never commit credentials or `.env` files.
