package tool

import (
	"fmt"

	toolspkg "ai_agent/harness/tools"
)

type Registry struct {
	tools map[string]toolspkg.Tool
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]toolspkg.Tool),
	}
}

func (r *Registry) Register(tool toolspkg.Tool) error {
	name := tool.Name()

	if _, ok := r.tools[name]; ok {
		return fmt.Errorf("Tool by name: %s already exists", name)
	}

	r.tools[name] = tool

	return nil
}

func (r *Registry) Get(name string) (tool toolspkg.Tool, ok bool) {
	tool, ok = r.tools[name]

	return tool, ok
}

func (r *Registry) GetAll() []toolspkg.Tool {
	result := make([]toolspkg.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, t)
	}
	return result
}

func NewDefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(NewList())
	r.Register(NewReadFile())
	r.Register(NewWriteFile())
	r.Register(NewTestRunner())
	return r
}
