package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ai_agent/harness"
	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
	"ai_agent/tool"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	setupSignalHandler(cancel)

	registry := createRegistry()
	tools := registry.GetAll()

	llmClient := createLLM()

	c := chat.New(createViewFactory)
	harness.NewHarness(c, llmClient, tools)
	if err := c.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func createLLM() llm.LLM {
	return stubLLM{}
}

type stubLLM struct{}

func (stubLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{
		Message: "This is a stub response. Implement LLM interface to connect to a real model.",
	}, nil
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
