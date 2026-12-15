package llm

import (
	"context"
	"encoding/json"

	toolpkg "ai_agent/harness/tools"
)

type CallID string

type Message interface {
	Content() string
}

type Request struct {
	Messages []Message
	Tools    []toolpkg.Descriptor
}

type ToolCall struct {
	Name      string
	CallID    CallID
	Arguments json.RawMessage
}

type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

type Response struct {
	Message   string
	ToolCalls []ToolCall
	Usage     Usage
}

type LLM interface {
	NextMessage(ctx context.Context, request Request) (response Response, err error)
	ContextWindow(ctx context.Context) (int, error)
}
