package test_runner

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTestRunner_Name(t *testing.T) {

	tr := newTestRunnerTool()

	name := tr.Name()

	assert.Equal(t, "test_runner", name)
}

func TestTestRunner_Description_Name(t *testing.T) {

	tr := newTestRunnerTool()

	desc := tr.Description()

	assert.Equal(t, "test_runner", desc.Name)
}

func TestTestRunner_Description_Description(t *testing.T) {

	tr := newTestRunnerTool()

	desc := tr.Description()

	assert.Equal(t, "Run Go tests and return results", desc.Description)
}

func TestTestRunner_Description_InputSchemaNotNil(t *testing.T) {

	tr := newTestRunnerTool()

	desc := tr.Description()

	assert.NotNil(t, desc.InputSchema)
}

func TestTestRunner_Description_InputSchemaValidJSON(t *testing.T) {

	tr := newTestRunnerTool()

	desc := tr.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
}

func TestTestRunner_Description_InputSchemaHasPackageProperty(t *testing.T) {

	tr := newTestRunnerTool()

	desc := tr.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	assert.Contains(t, props, "package")
}

func TestTestRunner_Description_InputSchemaHasVerboseProperty(t *testing.T) {

	tr := newTestRunnerTool()

	desc := tr.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	assert.Contains(t, props, "verbose")
}

func TestTestRunner_Description_InputSchemaHasTimeoutProperty(t *testing.T) {

	tr := newTestRunnerTool()

	desc := tr.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	assert.Contains(t, props, "timeout")
}

func TestTestRunner_Execute_Passes(t *testing.T) {

	tr := newTestRunnerTool()
	cmd := json.RawMessage(`{"package": "github.com/GoutamK2024/yaaa/harness/tools/list", "verbose": true}`)

	res, err := tr.Execute(cmd)

	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.True(t, out["passed"].(bool))
	output := out["output"].(string)
	assert.True(t, strings.Contains(output, "PASS") || strings.Contains(output, "ok"))
}

func TestTestRunner_Execute_DefaultPackage(t *testing.T) {

	tr := newTestRunnerWithFakeCommand(func(name string, args ...string) testCommand {
		return &fakeCommand{
			output: []byte("ok  github.com/GoutamK2024/yaaa/harness/tools  0.001s"),
			err:    nil,
		}
	})
	cmd := json.RawMessage(`{"package": ""}`)

	res, err := tr.Execute(cmd)

	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.True(t, out["passed"].(bool))
}

func TestTestRunner_Execute_VerboseFlag(t *testing.T) {

	capturedArgs := newCapturedArgs()
	tr := newTestRunnerWithFakeCommand(func(name string, args ...string) testCommand {
		capturedArgs.set(args)
		return &fakeCommand{
			output: []byte("ok  github.com/GoutamK2024/yaaa/harness/tools  0.001s"),
			err:    nil,
		}
	})
	cmd := json.RawMessage(`{"package": "github.com/GoutamK2024/yaaa/harness/tools", "verbose": true}`)

	res, err := tr.Execute(cmd)

	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.True(t, out["passed"].(bool))
	assert.Contains(t, capturedArgs.get(), "-v")
}

func TestTestRunner_Execute_TimeoutFlag(t *testing.T) {

	capturedArgs := newCapturedArgs()
	tr := newTestRunnerWithFakeCommand(func(name string, args ...string) testCommand {
		capturedArgs.set(args)
		return &fakeCommand{
			output: []byte("ok  github.com/GoutamK2024/yaaa/harness/tools  0.001s"),
			err:    nil,
		}
	})
	cmd := json.RawMessage(`{"package": "github.com/GoutamK2024/yaaa/harness/tools", "timeout": "30s"}`)

	res, err := tr.Execute(cmd)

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

	tr := newTestRunnerTool()

	_, err := tr.Execute(json.RawMessage(`{invalid`))

	require.Error(t, err)
}

func TestTestRunner_Execute_WrongTypeForVerboseReturnsError(t *testing.T) {

	tr := newTestRunnerTool()

	_, err := tr.Execute(json.RawMessage(`{"verbose": "true"}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "verbose")
	assert.Contains(t, err.Error(), "boolean")
}

func TestTestRunner_Execute_WrongTypeForTimeoutReturnsError(t *testing.T) {

	tr := newTestRunnerTool()

	_, err := tr.Execute(json.RawMessage(`{"timeout": 30}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "timeout")
	assert.Contains(t, err.Error(), "string")
}

func TestTestRunner_Execute_UnknownFieldReturnsError(t *testing.T) {

	tr := newTestRunnerTool()

	_, err := tr.Execute(json.RawMessage(`{"unknown": true}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown")
}

func TestTestRunner_Execute_CommandErrorReturnsFailed(t *testing.T) {

	tr := newTestRunnerWithFakeCommand(func(name string, args ...string) testCommand {
		return &fakeCommand{
			output: []byte("FAIL  github.com/GoutamK2024/yaaa/harness/tools  0.001s"),
			err:    errors.New("exit status 1"),
		}
	})
	cmd := json.RawMessage(`{"package": "github.com/GoutamK2024/yaaa/harness/tools"}`)

	res, err := tr.Execute(cmd)

	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.False(t, out["passed"].(bool))
	assert.NotNil(t, out["error"])
}

func newTestRunnerTool() TestRunner {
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

func TestTestRunner_Command_DefaultsToRealCommand(t *testing.T) {
	tr := TestRunner{}

	cmd := tr.command("go", "version")

	assert.NotNil(t, cmd)
}
