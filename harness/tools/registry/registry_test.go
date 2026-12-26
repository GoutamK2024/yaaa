package registry

import (
	"encoding/json"
	"testing"

	"github.com/GoutamK2024/yaaa/harness/tools"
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

	r := registryWithTools(t, "a", "b", "c")

	for _, name := range []string{"a", "b", "c"} {
		t.Run(name, func(t *testing.T) {

			got, _ := r.Get(name)

			assert.Equal(t, name, got.Name())
		})
	}
}

type fakeTool struct {
	name string
	desc tools.Descriptor
}

func (f fakeTool) Name() string                                      { return f.name }
func (f fakeTool) Description() tools.Descriptor                     { return f.desc }
func (f fakeTool) Execute(json.RawMessage) (tools.ToolResult, error) { return tools.ToolResult{}, nil }

func fakeToolWithDesc(name string) fakeTool {
	return fakeTool{name: name, desc: tools.Descriptor{Name: name, Description: name}}
}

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

func originalTool(name string) tools.Tool {
	return fakeTool{name: name, desc: tools.Descriptor{Description: "original"}}
}

func replacementTool(name string) tools.Tool {
	return fakeTool{name: name, desc: tools.Descriptor{Description: "replacement"}}
}

func newRegistry(t *testing.T, names ...string) *Registry {
	t.Helper()
	r := NewRegistry()
	for _, name := range names {
		registerTool(t, r, fakeToolWithDesc(name))
	}
	return r
}

func registerTool(t *testing.T, r *Registry, tool tools.Tool) {
	t.Helper()
	require.NoError(t, r.Register(tool))
}

func TestRegistry_GetAllDescriptorsReturnsAllDescriptors(t *testing.T) {
	r := registryWithTools(t, "a", "b", "c")

	descriptors := r.GetAllDescriptors()

	require.Len(t, descriptors, 3)
	names := make(map[string]bool)
	for _, desc := range descriptors {
		names[desc.Name] = true
	}
	assert.True(t, names["a"])
	assert.True(t, names["b"])
	assert.True(t, names["c"])
}

func TestRegistry_GetAllDescriptorsIncludesDescription(t *testing.T) {
	r := registryWithTools(t, "a", "b", "c")

	descriptors := r.GetAllDescriptors()

	require.Len(t, descriptors, 3)
	for _, desc := range descriptors {
		assert.Equal(t, desc.Name, desc.Description)
	}
}
