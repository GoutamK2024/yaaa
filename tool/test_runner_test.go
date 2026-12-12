package tool

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestTestRunner_Name(t *testing.T) {
	tr := NewTestRunner()
	if tr.Name() != "test_runner" {
		t.Fatalf("Name() = %q, want %q", tr.Name(), "test_runner")
	}
}

func TestTestRunner_Description(t *testing.T) {
	tr := NewTestRunner()
	desc := tr.Description()
	if desc.Name != "test_runner" {
		t.Fatalf("Description.Name = %q, want %q", desc.Name, "test_runner")
	}
	if desc.Description != "Run Go tests and return results" {
		t.Fatalf("Description.Description = %q", desc.Description)
	}
	if desc.InputSchema == nil {
		t.Fatal("Description.InputSchema is nil")
	}
	var schema map[string]any
	if err := json.Unmarshal(desc.InputSchema, &schema); err != nil {
		t.Fatalf("InputSchema not valid JSON: %v", err)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatal("properties missing")
	}
	for _, prop := range []string{"package", "verbose", "timeout"} {
		if _, ok := props[prop]; !ok {
			t.Fatalf("property %q missing", prop)
		}
	}
}

func TestTestRunner_Execute_Passes(t *testing.T) {
	tr := NewTestRunner()
	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools", "verbose": true}`)
	res, err := tr.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	if !out["passed"].(bool) {
		t.Fatalf("expected passed=true for harness/tools, got %v", out)
	}
	output := out["output"].(string)
	if !strings.Contains(output, "PASS") && !strings.Contains(output, "ok") {
		t.Fatalf("output doesn't contain PASS/ok: %s", output)
	}
}

func TestTestRunner_Execute_DefaultPackage(t *testing.T) {
	tr := NewTestRunner()
	var capturedArgs []string
	tr.newCommand = func(name string, args ...string) testCommand {
		capturedArgs = args
		return &fakeCommand{
			output: []byte("ok  ai_agent/harness/tools  0.001s"),
			err:    nil,
		}
	}

	cmd := json.RawMessage(`{"package": ""}`)
	res, err := tr.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	if !out["passed"].(bool) {
		t.Fatalf("expected passed=true, got %v", out)
	}
	if len(capturedArgs) == 0 || capturedArgs[len(capturedArgs)-1] != "./..." {
		t.Fatalf("expected default package ./..., got args %v", capturedArgs)
	}
}

func TestTestRunner_Execute_Verbose(t *testing.T) {
	tr := NewTestRunner()
	var capturedArgs []string
	tr.newCommand = func(name string, args ...string) testCommand {
		capturedArgs = args
		return &fakeCommand{
			output: []byte("ok  ai_agent/harness/tools  0.001s"),
			err:    nil,
		}
	}

	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools", "verbose": true}`)
	res, err := tr.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	if !out["passed"].(bool) {
		t.Fatalf("expected passed=true, got %v", out)
	}
	foundVerbose := false
	for _, arg := range capturedArgs {
		if arg == "-v" {
			foundVerbose = true
			break
		}
	}
	if !foundVerbose {
		t.Fatalf("expected -v in args, got %v", capturedArgs)
	}
}

func TestTestRunner_Execute_Timeout(t *testing.T) {
	tr := NewTestRunner()
	var capturedArgs []string
	tr.newCommand = func(name string, args ...string) testCommand {
		capturedArgs = args
		return &fakeCommand{
			output: []byte("ok  ai_agent/harness/tools  0.001s"),
			err:    nil,
		}
	}

	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools", "timeout": "30s"}`)
	res, err := tr.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	if !out["passed"].(bool) {
		t.Fatalf("expected passed=true, got %v", out)
	}
	foundTimeout := false
	for i, arg := range capturedArgs {
		if arg == "-timeout" && i+1 < len(capturedArgs) && capturedArgs[i+1] == "30s" {
			foundTimeout = true
			break
		}
	}
	if !foundTimeout {
		t.Fatalf("expected -timeout 30s in args, got %v", capturedArgs)
	}
}

func TestTestRunner_Execute_InvalidJSON(t *testing.T) {
	tr := NewTestRunner()
	_, err := tr.Execute(json.RawMessage(`{invalid`))
	if err == nil {
		t.Fatal("Execute(invalid json) expected error, got nil")
	}
}

func TestTestRunner_Execute_CommandError(t *testing.T) {
	tr := NewTestRunner()
	tr.newCommand = func(name string, args ...string) testCommand {
		return &fakeCommand{
			output: []byte("FAIL  ai_agent/harness/tools  0.001s"),
			err:    errors.New("exit status 1"),
		}
	}

	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools"}`)
	res, err := tr.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	if out["passed"].(bool) {
		t.Fatalf("expected passed=false, got %v", out)
	}
	if out["error"] == nil {
		t.Fatal("expected error field")
	}
}

type fakeCommand struct {
	output []byte
	err    error
}

func (f *fakeCommand) CombinedOutput() ([]byte, error) {
	return f.output, f.err
}
