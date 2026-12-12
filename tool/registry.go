package tool

import (
	toolspkg "ai_agent/harness/tools"
)

type Registry = toolspkg.Registry

var NewRegistry = toolspkg.NewRegistry

func NewDefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(NewList())
	r.Register(NewReadFile())
	r.Register(NewWriteFile())
	r.Register(NewTestRunner())
	return r
}
