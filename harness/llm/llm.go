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

type UserMessage struct {
	content string
}

func (m UserMessage) Role() string    { return "user" }
func (m UserMessage) Content() string { return m.content }

func NewUserMessage(content string) UserMessage {
	return UserMessage{content: content}
}

type SystemMessage struct {
	content string
}

func (m SystemMessage) Role() string    { return "system" }
func (m SystemMessage) Content() string { return m.content }

func NewSystemMessage(content string) SystemMessage {
	return SystemMessage{content: content}
}

type ToolMessage struct {
	content string
	callID  string
}

func (m ToolMessage) Role() string    { return "tool" }
func (m ToolMessage) Content() string { return m.content }
func (m ToolMessage) CallID() string  { return m.callID }

func NewToolMessage(content, callID string) ToolMessage {
	return ToolMessage{content: content, callID: callID}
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
