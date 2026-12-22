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

Never commit credentials or `.env` files.
