package tool

import (
	"encoding/json"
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
	// Test with a package that we know passes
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

func TestTestRunner_Execute_Fails(t *testing.T) {
	// Test with a non-existent package (should fail)
	tr := NewTestRunner()
	cmd := json.RawMessage(`{"package": "./nonexistent/"}`)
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
	output := out["output"].(string)
	if !strings.Contains(output, "FAIL") && !strings.Contains(output, "no test files") {
		t.Fatalf("output doesn't contain FAIL/no test files: %s", output)
	}
}

func TestTestRunner_Execute_DefaultPackage(t *testing.T) {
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
}

func TestTestRunner_Execute_Timeout(t *testing.T) {
	tr := NewTestRunner()
	cmd := json.RawMessage(`{"package": "ai_agent/harness/tools", "timeout": "10s"}`)
	res, err := tr.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	if !out["passed"].(bool) {
		t.Fatalf("expected passed=true with timeout, got %v", out)
	}
}

func TestTestRunner_Execute_InvalidPackage(t *testing.T) {
	tr := NewTestRunner()
	cmd := json.RawMessage(`{"package": "not/a/valid/package"}`)
	res, err := tr.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	// Should fail gracefully
	if out["passed"].(bool) {
		t.Fatalf("expected passed=false for invalid package, got %v", out)
	}
}
