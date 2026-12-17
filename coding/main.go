package main

import (
	"fmt"
	"os"

	"ai_agent/coding/tools"
	"ai_agent/harness"
	toolspkg "ai_agent/harness/tools"
)

func main() {
	registry, err := createRegistry()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating registry: %v\n", err)
		os.Exit(1)
	}
	err = harness.Start(harness.StartOptions{
		SystemPrompt: SystemPrompt,
		Registry:     registry,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func createRegistry() (*toolspkg.Registry, error) {
	registry := toolspkg.NewRegistry()
	if err := registry.Register(tools.NewList()); err != nil {
		return nil, err
	}
	if err := registry.Register(tools.NewReadFile()); err != nil {
		return nil, err
	}
	if err := registry.Register(tools.NewWriteFile()); err != nil {
		return nil, err
	}
	if err := registry.Register(tools.NewTestRunner()); err != nil {
		return nil, err
	}
	return registry, nil
}
