package main

import (
	"context"
	"fmt"
	"os"

	"ai_agent/coding/tools"
	"ai_agent/harness"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
	"ai_agent/llm/sarvam"

	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	registry, err := createRegistry()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating registry: %v\n", err)
		os.Exit(1)
	}

	llmProvider, err := createSarvamLLM()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating LLM: %v\n", err)
		os.Exit(1)
	}

	startOptions := harness.StartOptions{
		SystemPrompt: SystemPrompt,
		Registry:     registry,
	}

	err = harness.Start(ctx, startOptions, llmProvider)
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

func createSarvamLLM() (llm.Provider, error) {
	err := godotenv.Load("coding/.env")
	if err != nil {
		return nil, err
	}

	apiKey := os.Getenv("SARVAM_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("SARVAM_API_KEY not set in .env")
	}

	return sarvam.New(apiKey), nil
}
