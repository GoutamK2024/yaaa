# Testing Guidelines

## Unit Testing Principles

- Don't mock unless absolutely necessary. Only mock external dependencies that cannot be tested directly (e.g. UI, network). Prefer real objects for internal code.
- Use asserts from `github.com/stretchr/testify/assert` (and `require` where a failure should stop the test) instead of manual `if` checks.
- Each unit test case should test BEHAVIOUR, not implementation details.
- Make unit tests readable, almost like plain English.
- Use small helper functions that create default objects. When testing a specific feature, build the default object and override only the necessary values, or add a small focused helper.
- Keep the test case function focused on only the important parts being tested. Hide non-important setup in smaller helper functions.
- Avoid too many asserts/require/NoError in a single test. Too many assertions usually means the test is validating too many things. Split it into separate test cases, each validating one behaviour.

## ACT Strategy (Arrange-Act-Assert)

Structure each test case in three clear phases:

```go
func TestRegistry_ReturnsToolByName(t *testing.T) {
	// Arrange
	r := registryWithTool(t, "echo")

	// Act
	got, _ := r.Get("echo")

	// Assert
	assert.Equal(t, "echo", got.Name())
}
```

- **Arrange** — Set up test data, create objects, configure mocks/helpers. Use semantic helper functions (`emptyRegistry`, `registryWithTool`, `originalTool`).
- **Act** — Execute the single behaviour under test (one method call).
- **Assert** — Verify the outcome with a single meaningful assertion per test.

### Benefits
- Readability: the three phases are visually distinct
- Maintainability: setup changes in one place, behaviour in another
- Debugging: easy to isolate which phase fails

### Enforcement
- Each test function MUST have exactly one Act phase (one behaviour)
- Assert phase should contain one primary assertion (supplementary `require` for preconditions is acceptable in Arrange)
- If you find multiple assertions, split into separate test cases