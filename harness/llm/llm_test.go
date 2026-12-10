package llm

import (
	"encoding/json"
	"testing"
)

func TestUserMessage(t *testing.T) {
	msg := NewUserMessage("hello")
	if msg.Role() != "user" {
		t.Fatalf("Role() = %q, want %q", msg.Role(), "user")
	}
	if msg.Content() != "hello" {
		t.Fatalf("Content() = %q, want %q", msg.Content(), "hello")
	}
}

func TestSystemMessage(t *testing.T) {
	msg := NewSystemMessage("system prompt")
	if msg.Role() != "system" {
		t.Fatalf("Role() = %q, want %q", msg.Role(), "system")
	}
	if msg.Content() != "system prompt" {
		t.Fatalf("Content() = %q, want %q", msg.Content(), "system prompt")
	}
}

func TestToolMessage(t *testing.T) {
	msg := NewToolMessage("result", "call_123")
	if msg.Role() != "tool" {
		t.Fatalf("Role() = %q, want %q", msg.Role(), "tool")
	}
	if msg.Content() != "result" {
		t.Fatalf("Content() = %q, want %q", msg.Content(), "result")
	}
	if msg.CallID() != "call_123" {
		t.Fatalf("CallID() = %q, want %q", msg.CallID(), "call_123")
	}
}

func TestRequest_Messages(t *testing.T) {
	req := Request{
		Messages: []Message{
			NewSystemMessage("system"),
			NewUserMessage("user"),
			NewToolMessage("tool", "id"),
		},
	}
	if len(req.Messages) != 3 {
		t.Fatalf("len(Messages) = %d, want 3", len(req.Messages))
	}
	if req.Messages[0].Role() != "system" {
		t.Fatalf("first role = %q, want system", req.Messages[0].Role())
	}
	if req.Messages[1].Role() != "user" {
		t.Fatalf("second role = %q, want user", req.Messages[1].Role())
	}
	if req.Messages[2].Role() != "tool" {
		t.Fatalf("third role = %q, want tool", req.Messages[2].Role())
	}
}

func TestAssistantMessage(t *testing.T) {
	tc := ToolCall{Name: "list_files", CallID: "call_1", Arguments: json.RawMessage(`{}`)}
	msg := NewAssistantMessage("I'll list files", tc)
	if msg.Role() != "assistant" {
		t.Fatalf("Role() = %q, want %q", msg.Role(), "assistant")
	}
	if msg.Content() != "I'll list files" {
		t.Fatalf("Content() = %q, want %q", msg.Content(), "I'll list files")
	}
	calls := msg.ToolCalls()
	if len(calls) != 1 {
		t.Fatalf("len(ToolCalls()) = %d, want 1", len(calls))
	}
	if calls[0].Name != "list_files" {
		t.Fatalf("ToolCall.Name = %q, want %q", calls[0].Name, "list_files")
	}
}
