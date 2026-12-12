package main

import (
	"context"
	"fmt"
	"os"

	"ai_agent/harness"
	"ai_agent/harness/llm"
)

type stubLLM struct{}

func (stubLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{
		Message: "This is a stub response. Implement LLM interface to connect to a real model.",
	}, nil
}

func main() {
	ctx := context.Background()
	l := stubLLM{}

	if err := harness.Start(ctx, l); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
