package main

import (
	"fmt"
	"os"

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
	return registry, nil
}
