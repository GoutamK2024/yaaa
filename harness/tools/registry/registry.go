package registry

import (
	"fmt"

	"github.com/GoutamK2024/yaaa/harness/tools"
)

type Registry struct {
	tools map[string]tools.Tool
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]tools.Tool),
	}
}

func (r *Registry) Register(tool tools.Tool) error {
	name := tool.Name()

	if _, ok := r.tools[name]; ok {
		return fmt.Errorf("Tool by name: %s already exists", name)
	}

	r.tools[name] = tool

	return nil
}

func (r *Registry) Get(name string) (tool tools.Tool, ok bool) {
	tool, ok = r.tools[name]

	return tool, ok
}

func (r *Registry) getAll() []tools.Tool {
	result := make([]tools.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, t)
	}
	return result
}

func (r *Registry) GetAllDescriptors() []tools.Descriptor {
	toolsList := r.getAll()
	descriptors := make([]tools.Descriptor, 0, len(toolsList))
	for _, t := range toolsList {
		descriptors = append(descriptors, t.Description())
	}
	return descriptors
}
