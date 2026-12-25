package main

import (
	"context"
	"fmt"
	"os"

	"github.com/GoutamK2024/yaaa/harness"
	"github.com/GoutamK2024/yaaa/harness/llm"
	"github.com/GoutamK2024/yaaa/harness/tools/list"
	"github.com/GoutamK2024/yaaa/harness/tools/read_file"
	"github.com/GoutamK2024/yaaa/harness/tools/registry"
	"github.com/GoutamK2024/yaaa/harness/tools/test_runner"
	"github.com/GoutamK2024/yaaa/harness/tools/write_file"
	"github.com/GoutamK2024/yaaa/llm/sarvam"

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

func createRegistry() (*registry.Registry, error) {
	registry := registry.NewRegistry()
	if err := registry.Register(list.NewList()); err != nil {
		return nil, err
	}
	if err := registry.Register(read_file.NewReadFile()); err != nil {
		return nil, err
	}
	if err := registry.Register(write_file.NewWriteFile()); err != nil {
		return nil, err
	}
	if err := registry.Register(test_runner.NewTestRunner()); err != nil {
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
