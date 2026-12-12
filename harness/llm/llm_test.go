package llm

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewUserMessage(t *testing.T) {
	msg := NewUserMessage("hello")
	require.Equal(t, "hello", msg.Content())
}

func TestNewSystemMessage(t *testing.T) {
	msg := NewSystemMessage("system prompt")
	require.Equal(t, "system prompt", msg.Content())
}

func TestNewToolMessage_Content(t *testing.T) {
	msg := NewToolMessage("result", "call_123")
	require.Equal(t, "result", msg.Content())
}

func TestNewToolMessage_CallID(t *testing.T) {
	msg := NewToolMessage("result", "call_123")
	require.Equal(t, CallID("call_123"), msg.CallID())
}

func TestRequest_Messages(t *testing.T) {
	req := Request{
		Messages: []Message{
			NewSystemMessage("system"),
			NewUserMessage("user"),
			NewToolMessage("tool", "id"),
		},
	}
	require.Len(t, req.Messages, 3)
}

func TestNewAssistantMessage_Content(t *testing.T) {
	tc := ToolCall{Name: "list_files", CallID: "call_1", Arguments: json.RawMessage(`{}`)}
	msg := NewAssistantMessage("I'll list files", tc)
	require.Equal(t, "I'll list files", msg.Content())
}

func TestNewAssistantMessage_ToolCalls(t *testing.T) {
	tc := ToolCall{Name: "list_files", CallID: "call_1", Arguments: json.RawMessage(`{}`)}
	msg := NewAssistantMessage("I'll list files", tc)
	calls := msg.ToolCalls()
	require.Len(t, calls, 1)
	require.Equal(t, "list_files", calls[0].Name)
}
