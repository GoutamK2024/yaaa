package tool

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegistry_EmptyReturnsNotFound(t *testing.T) {
	r := emptyRegistry(t)

	_, found := r.Get("missing")

	assert.False(t, found)
}

func TestRegistry_FindsRegisteredTool(t *testing.T) {
	r := registryWithTool(t, "echo")

	_, found := r.Get("echo")

	assert.True(t, found)
}

func TestRegistry_ReturnsToolByName(t *testing.T) {
	r := registryWithTool(t, "echo")

	got, _ := r.Get("echo")

	assert.Equal(t, "echo", got.Name())
}

func TestRegistry_UnknownNameReturnsNotFound(t *testing.T) {
	r := registryWithTool(t, "known")

	_, found := r.Get("unknown")

	assert.False(t, found)
}

func TestRegistry_RejectsDuplicateName(t *testing.T) {
	r := registryWithTool(t, "dup")

	err := r.Register(fakeTool{name: "dup"})

	assert.Error(t, err)
}

func TestRegistry_KeepsOriginalOnDuplicate(t *testing.T) {
	r := emptyRegistry(t)
	registerTool(t, r, originalTool("dup"))
	_ = r.Register(replacementTool("dup"))

	got, _ := r.Get("dup")

	assert.Equal(t, "original", got.Description().Description)
}

func TestRegistry_EachToolIsIndependentlyRetrievable(t *testing.T) {
	// Arrange
	r := registryWithTools(t, "a", "b", "c")

	for _, name := range []string{"a", "b", "c"} {
		t.Run(name, func(t *testing.T) {
			// Act
			got, _ := r.Get(name)

			// Assert
			assert.Equal(t, name, got.Name())
		})
	}
}

type fakeTool struct {
	name string
	desc Descriptor
}

func (f fakeTool) Name() string                                { return f.name }
func (f fakeTool) Description() Descriptor                     { return f.desc }
func (f fakeTool) Execute(json.RawMessage) (ToolResult, error) { return ToolResult{}, nil }

func emptyRegistry(t *testing.T) *Registry {
	t.Helper()
	return newRegistry(t)
}

func registryWithTool(t *testing.T, name string) *Registry {
	t.Helper()
	return newRegistry(t, name)
}

func registryWithTools(t *testing.T, names ...string) *Registry {
	t.Helper()
	return newRegistry(t, names...)
}

func originalTool(name string) Tool {
	return fakeTool{name: name, desc: Descriptor{Description: "original"}}
}

func replacementTool(name string) Tool {
	return fakeTool{name: name, desc: Descriptor{Description: "replacement"}}
}

func newRegistry(t *testing.T, names ...string) *Registry {
	t.Helper()
	r := NewRegistry()
	for _, name := range names {
		registerTool(t, r, fakeTool{name: name})
	}
	return r
}

func registerTool(t *testing.T, r *Registry, tool Tool) {
	t.Helper()
	require.NoError(t, r.Register(tool))
}
