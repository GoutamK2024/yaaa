package tool

import "fmt"

type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

func (r *Registry) Register(tool Tool) error {
	name := tool.Name()

	if _, ok := r.tools[name]; ok {
		return fmt.Errorf("Tool by name: %s already exists", name)
	}

	r.tools[name] = tool

	return nil
}

func (r *Registry) Get(name string) (tool Tool, ok bool) {
	tool, ok = r.tools[name]

	return tool, ok
}

func (r *Registry) getAll() []Tool {
	result := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, t)
	}
	return result
}

func (r *Registry) GetAllDescriptors() []Descriptor {
	tools := r.getAll()
	descriptors := make([]Descriptor, 0, len(tools))
	for _, t := range tools {
		descriptors = append(descriptors, t.Description())
	}
	return descriptors
}
