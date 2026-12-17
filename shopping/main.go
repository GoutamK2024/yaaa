package main

import (
	"fmt"
	"os"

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
	return toolspkg.NewRegistry()
}
