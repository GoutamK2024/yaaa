package tool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	toolpkg "ai_agent/harness/tools"
)

func TestFileList_Name(t *testing.T) {
	l := NewList()
	if l.Name() != "list_files" {
		t.Fatalf("Name() = %q, want %q", l.Name(), "list_files")
	}
}

func TestFileList_Description(t *testing.T) {
	l := NewList()
	desc := l.Description()
	if desc.Name != "list_files" {
		t.Fatalf("Description.Name = %q, want %q", desc.Name, "list_files")
	}
	if desc.Description != "List files in a directory" {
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
	pathProp, ok := props["path"].(map[string]any)
	if !ok {
		t.Fatal("path property missing")
	}
	if pathProp["type"] != "string" {
		t.Fatalf("path.type = %v, want string", pathProp["type"])
	}
}

func TestFileList_Execute_EmptyPath(t *testing.T) {
	l := NewList()
	res, err := l.Execute(json.RawMessage(`{}`))
	if err == nil {
		t.Fatal("Execute({}) expected error, got nil")
	}
	if res.Content != "" {
		t.Fatalf("res.Content = %q, want empty", res.Content)
	}
}

func TestFileList_Execute_InvalidJSON(t *testing.T) {
	l := NewList()
	_, err := l.Execute(json.RawMessage(`{invalid`))
	if err == nil {
		t.Fatal("Execute(invalid json) expected error, got nil")
	}
}

func TestFileList_Execute_NotDirectory(t *testing.T) {
	l := NewList()
	tmpFile := filepath.Join(os.TempDir(), "testfile.txt")
	os.WriteFile(tmpFile, []byte("hello"), 0o644)
	defer os.Remove(tmpFile)

	cmd := json.RawMessage(`{"path": "` + tmpFile + `"}`)
	res, err := l.Execute(cmd)
	if err == nil {
		t.Fatal("Execute(file) expected error, got nil")
	}
	if res.Content != "" {
		t.Fatalf("res.Content = %q, want empty", res.Content)
	}
}

func TestFileList_Execute_NonExistentPath(t *testing.T) {
	l := NewList()
	cmd := json.RawMessage(`{"path": "/nonexistent/path/12345"}`)
	_, err := l.Execute(cmd)
	if err == nil {
		t.Fatal("Execute(nonexistent) expected error, got nil")
	}
}

func TestFileList_Execute_ListFiles(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "a.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(tmpDir, "b.txt"), []byte("b"), 0o644)
	os.Mkdir(filepath.Join(tmpDir, "subdir"), 0o755)

	l := NewList()
	cmd := json.RawMessage(`{"path": "` + tmpDir + `"}`)
	res, err := l.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	files, ok := out["files"].([]any)
	if !ok {
		t.Fatal("files missing or not array")
	}
	if len(files) != 3 {
		t.Fatalf("expected 3 entries, got %d: %v", len(files), files)
	}
	for _, f := range files {
		name, ok := f.(string)
		if !ok {
			t.Fatalf("file entry not string: %v", f)
		}
		if name != "a.txt" && name != "b.txt" && name != "subdir" {
			t.Fatalf("unexpected file: %q", name)
		}
	}
}

func TestFileList_ImplementsToolInterface(t *testing.T) {
	var _ toolpkg.Tool = NewList()
}
