package main

import (
	"fmt"
	"os"

	"ai_agent/coding/tools"
	"ai_agent/harness"
	toolspkg "ai_agent/harness/tools"
)

func main() {
	err := harness.Start(harness.StartOptions{
		SystemPrompt: SystemPrompt,
		Registry:     createRegistry(),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func createRegistry() *toolspkg.Registry {
	registry := toolspkg.NewRegistry()
	_ = registry.Register(tools.NewList())
	_ = registry.Register(tools.NewReadFile())
	_ = registry.Register(tools.NewWriteFile())
	_ = registry.Register(tools.NewTestRunner())
	return registry
}
