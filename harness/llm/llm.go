package llm

import (
	"context"
	"encoding/json"

	toolpkg "ai_agent/harness/tools"
)

type Message interface {
	Role() string
	Content() string
}

type Request struct {
	Messages []Message
	Tools    []toolpkg.Descriptor
}

type ToolCall struct {
	Name      string
	Arguments json.RawMessage
}

type Response struct {
	Message   string
	ToolCalls []ToolCall
}

type LLM interface {
	Execute(ctx context.Context, request Request) (response Response, err error)
}
