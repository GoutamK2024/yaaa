package tool

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTestRunner_Name(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	name := tr.Name()

	// Assert
	assert.Equal(t, "test_runner", name)
}

func TestTestRunner_Description_Name(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	desc := tr.Description()

	// Assert
	assert.Equal(t, "test_runner", desc.Name)
}

func TestTestRunner_Description_Description(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	desc := tr.Description()

	// Assert
	assert.Equal(t, "Run Go tests and return results", desc.Description)
}

func TestTestRunner_Description_InputSchemaNotNil(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	desc := tr.Description()

	// Assert
	assert.NotNil(t, desc.InputSchema)
}

func TestTestRunner_Description_InputSchemaValidJSON(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	desc := tr.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
}

func TestTestRunner_Description_InputSchemaHasPackageProperty(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	desc := tr.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	assert.Contains(t, props, "package")
}

func TestTestRunner_Description_InputSchemaHasVerboseProperty(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	desc := tr.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	assert.Contains(t, props, "verbose")
}

func TestTestRunner_Description_InputSchemaHasTimeoutProperty(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	desc := tr.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	assert.Contains(t, props, "timeout")
}

func TestTestRunner_Execute_Passes(t *testing.T) {
	// Arrange
	tr := newTestRunner()
	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools", "verbose": true}`)

	// Act
	res, err := tr.Execute(cmd)

	// Assert
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.True(t, out["passed"].(bool))
	output := out["output"].(string)
	assert.True(t, strings.Contains(output, "PASS") || strings.Contains(output, "ok"))
}

func TestTestRunner_Execute_DefaultPackage(t *testing.T) {
	// Arrange
	tr := newTestRunnerWithFakeCommand(func(name string, args ...string) testCommand {
		return &fakeCommand{
			output: []byte("ok  ai_agent/harness/tools  0.001s"),
			err:    nil,
		}
	})
	cmd := json.RawMessage(`{"package": ""}`)

	// Act
	res, err := tr.Execute(cmd)

	// Assert
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.True(t, out["passed"].(bool))
}

func TestTestRunner_Execute_VerboseFlag(t *testing.T) {
	// Arrange
	capturedArgs := newCapturedArgs()
	tr := newTestRunnerWithFakeCommand(func(name string, args ...string) testCommand {
		capturedArgs.set(args)
		return &fakeCommand{
			output: []byte("ok  ai_agent/harness/tools  0.001s"),
			err:    nil,
		}
	})
	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools", "verbose": true}`)

	// Act
	res, err := tr.Execute(cmd)

	// Assert
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.True(t, out["passed"].(bool))
	assert.Contains(t, capturedArgs.get(), "-v")
}

func TestTestRunner_Execute_TimeoutFlag(t *testing.T) {
	// Arrange
	capturedArgs := newCapturedArgs()
	tr := newTestRunnerWithFakeCommand(func(name string, args ...string) testCommand {
		capturedArgs.set(args)
		return &fakeCommand{
			output: []byte("ok  ai_agent/harness/tools  0.001s"),
			err:    nil,
		}
	})
	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools", "timeout": "30s"}`)

	// Act
	res, err := tr.Execute(cmd)

	// Assert
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.True(t, out["passed"].(bool))
	args := capturedArgs.get()
	foundTimeout := false
	for i, arg := range args {
		if arg == "-timeout" && i+1 < len(args) && args[i+1] == "30s" {
			foundTimeout = true
			break
		}
	}
	assert.True(t, foundTimeout)
}

func TestTestRunner_Execute_InvalidJSONReturnsError(t *testing.T) {
	// Arrange
	tr := newTestRunner()

	// Act
	_, err := tr.Execute(json.RawMessage(`{invalid`))

	// Assert
	require.Error(t, err)
}

func TestTestRunner_Execute_CommandErrorReturnsFailed(t *testing.T) {
	// Arrange
	tr := newTestRunnerWithFakeCommand(func(name string, args ...string) testCommand {
		return &fakeCommand{
			output: []byte("FAIL  ai_agent/harness/tools  0.001s"),
			err:    errors.New("exit status 1"),
		}
	})
	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools"}`)

	// Act
	res, err := tr.Execute(cmd)

	// Assert
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.False(t, out["passed"].(bool))
	assert.NotNil(t, out["error"])
}

func newTestRunner() TestRunner {
	return NewTestRunner()
}

func newTestRunnerWithFakeCommand(newCmd func(name string, args ...string) testCommand) TestRunner {
	return TestRunner{newCommand: newCmd}
}

type capturedArgs struct {
	args []string
}

func newCapturedArgs() *capturedArgs {
	return &capturedArgs{}
}

func (c *capturedArgs) set(args []string) {
	c.args = args
}

func (c *capturedArgs) get() []string {
	return c.args
}

type fakeCommand struct {
	output []byte
	err    error
}

func (f *fakeCommand) CombinedOutput() ([]byte, error) {
	return f.output, f.err
}
