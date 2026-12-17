package tools

import (
	"encoding/json"
	"os/exec"

	toolpkg "ai_agent/harness/tools"
)

const testRunnerSchema = `{
	"type": "object",
	"properties": {
		"package": {
			"type": "string",
			"description": "Go package to test (e.g., ./tool/..., ./...), empty for all"
		},
		"verbose": {
			"type": "boolean",
			"description": "Run tests in verbose mode"
		},
		"timeout": {
			"type": "string",
			"description": "Test timeout (e.g., 30s, 1m)"
		}
	},
	"required": [],
	"additionalProperties": false
}`

type TestRunner struct {
	newCommand func(name string, args ...string) testCommand
}

type testCommand interface {
	CombinedOutput() ([]byte, error)
}

func defaultCommand(name string, args ...string) testCommand {
	return exec.Command(name, args...)
}

func NewTestRunner() TestRunner {
	return TestRunner{newCommand: defaultCommand}
}

func (t TestRunner) command(name string, args ...string) testCommand {
	if t.newCommand != nil {
		return t.newCommand(name, args...)
	}
	return defaultCommand(name, args...)
}

func (t TestRunner) Name() string {
	return "test_runner"
}

func (t TestRunner) Description() toolpkg.Descriptor {
	return toolpkg.Descriptor{
		Name:        t.Name(),
		Description: "Run Go tests and return results",
		InputSchema: json.RawMessage(testRunnerSchema),
	}
}

func (t TestRunner) Execute(cmd json.RawMessage) (toolpkg.ToolResult, error) {
	if err := toolpkg.ValidateArgs(json.RawMessage(testRunnerSchema), cmd); err != nil {
		return toolpkg.ToolResult{}, err
	}

	var args struct {
		Package string `json:"package"`
		Verbose bool   `json:"verbose"`
		Timeout string `json:"timeout"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return toolpkg.ToolResult{}, err
	}

	pkg := args.Package
	if pkg == "" {
		pkg = "./..."
	}

	testArgs := []string{"test"}
	if args.Verbose {
		testArgs = append(testArgs, "-v")
	}
	if args.Timeout != "" {
		testArgs = append(testArgs, "-timeout", args.Timeout)
	}
	testArgs = append(testArgs, pkg)

	cmdExec := t.command("go", testArgs...)
	output, err := cmdExec.CombinedOutput()
	outputStr := string(output)

	result := map[string]any{
		"package": pkg,
		"output":  outputStr,
		"passed":  err == nil,
	}
	if err != nil {
		result["error"] = err.Error()
	}

	resultJSON, _ := json.Marshal(result)
	return toolpkg.ToolResult{Content: string(resultJSON)}, nil
}
