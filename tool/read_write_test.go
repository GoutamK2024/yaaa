package tool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReadFile_Name(t *testing.T) {
	r := NewReadFile()
	if r.Name() != "read_file" {
		t.Fatalf("Name() = %q, want %q", r.Name(), "read_file")
	}
}

func TestReadFile_Description(t *testing.T) {
	r := NewReadFile()
	desc := r.Description()
	if desc.Name != "read_file" {
		t.Fatalf("Description.Name = %q, want %q", desc.Name, "read_file")
	}
	if desc.Description != "Read contents of a file" {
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

func TestReadFile_Execute_EmptyPath(t *testing.T) {
	r := NewReadFile()
	res, err := r.Execute(json.RawMessage(`{}`))
	if err == nil {
		t.Fatal("Execute({}) expected error, got nil")
	}
	if res.Content != "" {
		t.Fatalf("res.Content = %q, want empty", res.Content)
	}
}

func TestReadFile_Execute_InvalidJSON(t *testing.T) {
	r := NewReadFile()
	_, err := r.Execute(json.RawMessage(`{invalid`))
	if err == nil {
		t.Fatal("Execute(invalid json) expected error, got nil")
	}
}

func TestReadFile_Execute_NonExistent(t *testing.T) {
	r := NewReadFile()
	cmd := json.RawMessage(`{"path": "/nonexistent/file.txt"}`)
	res, err := r.Execute(cmd)
	if err == nil {
		t.Fatal("Execute(nonexistent) expected error, got nil")
	}
	if res.Content != "" {
		t.Fatalf("res.Content = %q, want empty", res.Content)
	}
}

func TestReadFile_Execute_ReadsContent(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.txt")
	expectedContent := "hello world\nline 2"
	os.WriteFile(filePath, []byte(expectedContent), 0o644)

	r := NewReadFile()
	cmd := json.RawMessage(`{"path": "` + filePath + `"}`)
	res, err := r.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	content, ok := out["content"].(string)
	if !ok {
		t.Fatal("content missing or not string")
	}
	if content != expectedContent {
		t.Fatalf("content = %q, want %q", content, expectedContent)
	}
}

func TestWriteFile_Name(t *testing.T) {
	w := NewWriteFile()
	if w.Name() != "write_file" {
		t.Fatalf("Name() = %q, want %q", w.Name(), "write_file")
	}
}

func TestWriteFile_Description(t *testing.T) {
	w := NewWriteFile()
	desc := w.Description()
	if desc.Name != "write_file" {
		t.Fatalf("Description.Name = %q, want %q", desc.Name, "write_file")
	}
	if desc.Description != "Write content to a file" {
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
	contentProp, ok := props["content"].(map[string]any)
	if !ok {
		t.Fatal("content property missing")
	}
	if contentProp["type"] != "string" {
		t.Fatalf("content.type = %v, want string", contentProp["type"])
	}
}

func TestWriteFile_Execute_EmptyPath(t *testing.T) {
	w := NewWriteFile()
	res, err := w.Execute(json.RawMessage(`{"content": "test"}`))
	if err == nil {
		t.Fatal("Execute(empty path) expected error, got nil")
	}
	if res.Content != "" {
		t.Fatalf("res.Content = %q, want empty", res.Content)
	}
}

func TestWriteFile_Execute_InvalidJSON(t *testing.T) {
	w := NewWriteFile()
	_, err := w.Execute(json.RawMessage(`{invalid`))
	if err == nil {
		t.Fatal("Execute(invalid json) expected error, got nil")
	}
}

func TestWriteFile_Execute_WritesContent(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "output.txt")
	writeContent := "written content"

	w := NewWriteFile()
	cmd := json.RawMessage(`{"path": "` + filePath + `", "content": "` + writeContent + `"}`)
	res, err := w.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		t.Fatalf("res.Content not valid JSON: %v", err)
	}
	success, ok := out["success"].(bool)
	if !ok || !success {
		t.Fatal("success not true")
	}
	outPath, ok := out["path"].(string)
	if !ok || outPath != filePath {
		t.Fatalf("path = %q, want %q", outPath, filePath)
	}

	readContent, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("reading back file: %v", err)
	}
	if string(readContent) != writeContent {
		t.Fatalf("file content = %q, want %q", string(readContent), writeContent)
	}
}

func TestWriteFile_Execute_OverwritesExisting(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "existing.txt")
	os.WriteFile(filePath, []byte("old"), 0o644)

	w := NewWriteFile()
	cmd := json.RawMessage(`{"path": "` + filePath + `", "content": "new"}`)
	res, err := w.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	readContent, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("reading back file: %v", err)
	}
	if string(readContent) != "new" {
		t.Fatalf("file not overwritten: %q", string(readContent))
	}
	if res.Content == "" {
		t.Fatal("res.Content empty")
	}
}

func TestWriteFile_Execute_NonExistentDir(t *testing.T) {
	w := NewWriteFile()
	cmd := json.RawMessage(`{"path": "/nonexistent/dir/file.txt", "content": "test"}`)
	res, err := w.Execute(cmd)
	if err == nil {
		t.Fatal("Execute(nonexistent dir) expected error, got nil")
	}
	if res.Content != "" {
		t.Fatalf("res.Content = %q, want empty", res.Content)
	}
}
