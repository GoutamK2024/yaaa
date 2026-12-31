package llm

import (
	"context"
	"encoding/json"

	toolpkg "github.com/GoutamK2024/yaaa/harness/tools"
)

type CallID string

type Message interface {
	Content() string
}

type ReasoningEffort string

const (
	ReasoningEffortOff ReasoningEffort = "off"
)

type Request struct {
	Messages        []Message
	Tools           []toolpkg.Descriptor
	ReasoningEffort ReasoningEffort
	ResponseSchema  *ResponseSchema
}

type ResponseSchema struct {
	Name        string
	Description string
	Schema      json.RawMessage
	Strict      bool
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
	Message          string
	ReasoningContent string
	FinishReason     FinishReason
	RawFinishReason  string
	ToolCalls        []ToolCall
	Usage            Usage
}

type ReasoningOptions struct {
	Efforts []ReasoningEffort
	Default ReasoningEffort
}

type FinishReason string

const (
	FinishReasonUnknown       FinishReason = "unknown"
	FinishReasonStop          FinishReason = "stop"
	FinishReasonLength        FinishReason = "length"
	FinishReasonToolCalls     FinishReason = "tool_calls"
	FinishReasonContentFilter FinishReason = "content_filter"
	FinishReasonRefusal       FinishReason = "refusal"
)

type Provider interface {
	NextMessage(ctx context.Context, request Request) (response Response, err error)
	ContextWindow(ctx context.Context) (int, error)
	ReasoningOptions(ctx context.Context) (ReasoningOptions, error)
}
