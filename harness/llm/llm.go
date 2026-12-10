package llm

import (
	"context"
	"encoding/json"

	toolpkg "ai_agent/harness/tools"
)

type CallID string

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
	CallID    CallID
	Arguments json.RawMessage
}

type Response struct {
	Message   string
	ToolCalls []ToolCall
}

type LLM interface {
	NextMessage(ctx context.Context, request Request) (response Response, err error)
}
