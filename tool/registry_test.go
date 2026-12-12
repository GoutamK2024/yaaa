package tool

import (
	"testing"

	toolpkg "ai_agent/harness/tools"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("NewRegistry returned nil")
	}
	if len(r.GetAll()) != 0 {
		t.Fatalf("expected empty registry, got %d tools", len(r.GetAll()))
	}
}

func TestRegistry_Register_Success(t *testing.T) {
	r := NewRegistry()
	t1 := NewList()
	if err := r.Register(t1); err != nil {
		t.Fatalf("Register(t1) unexpected error: %v", err)
	}
}

func TestRegistry_Register_Duplicate(t *testing.T) {
	r := NewRegistry()
	t1 := NewList()
	if err := r.Register(t1); err != nil {
		t.Fatalf("Register(t1) unexpected error: %v", err)
	}
	t2 := NewList()
	if err := r.Register(t2); err == nil {
		t.Fatal("Register(duplicate) expected error, got nil")
	}
}

func TestRegistry_Get_Found(t *testing.T) {
	r := NewRegistry()
	t1 := NewList()
	if err := r.Register(t1); err != nil {
		t.Fatalf("Register unexpected error: %v", err)
	}
	got, ok := r.Get("list_files")
	if !ok {
		t.Fatal("Get(list_files) expected found, got not found")
	}
	if got != t1 {
		t.Fatalf("Get returned different tool: %v vs %v", got, t1)
	}
}

func TestRegistry_Get_NotFound(t *testing.T) {
	r := NewRegistry()
	got, ok := r.Get("nonexistent")
	if ok {
		t.Fatalf("Get(nonexistent) expected not found, got %v", got)
	}
}

func TestRegistry_GetAll(t *testing.T) {
	r := NewRegistry()
	t1 := NewList()
	t2 := NewReadFile()
	if err := r.Register(t1); err != nil {
		t.Fatalf("Register(t1) error: %v", err)
	}
	if err := r.Register(t2); err != nil {
		t.Fatalf("Register(t2) error: %v", err)
	}
	all := r.GetAll()
	if len(all) != 2 {
		t.Fatalf("GetAll() len = %d, want 2", len(all))
	}
	names := make(map[string]bool)
	for _, tool := range all {
		names[tool.Name()] = true
	}
	if !names["list_files"] || !names["read_file"] {
		t.Fatalf("unexpected tool names: %v", names)
	}
}

func TestNewDefaultRegistry(t *testing.T) {
	r := NewDefaultRegistry()
	all := r.GetAll()
	if len(all) != 4 {
		t.Fatalf("NewDefaultRegistry() len = %d, want 4", len(all))
	}
	expected := map[string]bool{
		"list_files":  true,
		"read_file":   true,
		"write_file":  true,
		"test_runner": true,
	}
	for _, tool := range all {
		if !expected[tool.Name()] {
			t.Fatalf("unexpected tool in default registry: %s", tool.Name())
		}
		delete(expected, tool.Name())
	}
	if len(expected) > 0 {
		t.Fatalf("missing tools in default registry: %v", expected)
	}
}

func TestRegistry_ImplementsToolInterface(t *testing.T) {
	var _ toolpkg.Tool = NewList()
	var _ toolpkg.Tool = NewReadFile()
	var _ toolpkg.Tool = NewWriteFile()
	var _ toolpkg.Tool = NewTestRunner()
}
