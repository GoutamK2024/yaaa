package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"ai_agent/harness"
	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
	"ai_agent/llm/sarvam"
	"ai_agent/tool"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	setupSignalHandler(cancel)

	registry := createRegistry()

	llmClient := createLLM()

	c := chat.New(createViewFactory)
	harness.NewHarness(c, llmClient, registry)
	if err := c.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func createLLM() llm.LLM {
	_ = godotenv.Load()

	apiKey := os.Getenv("SARVAM_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "SARVAM_API_KEY not set in .env")
		os.Exit(1)
	}

	return sarvam.New(apiKey)
}

func createRegistry() *toolspkg.Registry {
	registry := toolspkg.NewRegistry()
	registry.Register(tool.NewList())
	registry.Register(tool.NewReadFile())
	registry.Register(tool.NewWriteFile())
	registry.Register(tool.NewTestRunner())
	return registry
}

func setupSignalHandler(cancel context.CancelFunc) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()
}

func createViewFactory(c *chat.Chat) chat.ViewRunner {
	return chat.NewView(c)
}
