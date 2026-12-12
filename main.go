package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ai_agent/harness"
	"ai_agent/harness/llm"
	"ai_agent/tool"
)

type stubLLM struct{}

func (stubLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{
		Message: "This is a stub response. Implement LLM interface to connect to a real model.",
	}, nil
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	// Get all registered tools
	registry := tool.NewDefaultRegistry()
	tools := registry.GetAll()

	l := stubLLM{}

	if err := harness.Start(ctx, l, tools); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
