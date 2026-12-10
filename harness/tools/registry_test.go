package harness

import (
	"encoding/json"
	"testing"
)

type fakeTool struct{ name string }

func (f fakeTool) Name() string                                { return f.name }
func (f fakeTool) Description() Descriptor                     { return Descriptor{} }
func (f fakeTool) Execute(json.RawMessage) (ToolResult, error) { return ToolResult{}, nil }

func TestNewRegistryIsEmpty(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("NewRegistry() returned nil")
	}
	if _, ok := r.Get("missing"); ok {
		t.Fatal("Get() on empty registry = found, want not found")
	}
}

func TestRegisterAndGet(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(fakeTool{name: "echo"}); err != nil {
		t.Fatalf("Register() unexpected error: %v", err)
	}
	got, ok := r.Get("echo")
	if !ok {
		t.Fatal("Get() = not found, want found")
	}
	if got.Name() != "echo" {
		t.Fatalf("Get().Name() = %q, want %q", got.Name(), "echo")
	}
}

func TestRegisterDuplicate(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(fakeTool{name: "dup"}); err != nil {
		t.Fatalf("first Register() unexpected error: %v", err)
	}
	if err := r.Register(fakeTool{name: "dup"}); err == nil {
		t.Fatal("second Register() = nil, want duplicate-name error")
	}
	if got, ok := r.Get("dup"); !ok || got.Name() != "dup" {
		t.Fatal("duplicate Register() should not overwrite existing tool")
	}
}

func TestGetMissing(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(fakeTool{name: "known"}); err != nil {
		t.Fatalf("Register() unexpected error: %v", err)
	}
	if tool, ok := r.Get("unknown"); ok || tool != nil {
		t.Fatalf("Get(unknown) = (%v, %v), want (nil, false)", tool, ok)
	}
}

func TestRegisterMultiple(t *testing.T) {
	r := NewRegistry()
	for _, n := range []string{"a", "b", "c"} {
		if err := r.Register(fakeTool{name: n}); err != nil {
			t.Fatalf("Register(%q) unexpected error: %v", n, err)
		}
	}
	for _, n := range []string{"a", "b", "c"} {
		if _, ok := r.Get(n); !ok {
			t.Fatalf("Get(%q) = not found, want found", n)
		}
	}
}
