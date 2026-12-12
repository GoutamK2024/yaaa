package harness

import (
	"context"
	"encoding/json"
	"testing"

	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
)

type stubLLM struct{}

func (stubLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{
		Message: "This is a stub response.",
	}, nil
}

type errorLLM struct{}

func (errorLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{}, errTestLLM
}

var errTestLLM = &testLLMError{}

type testLLMError struct{}

func (e *testLLMError) Error() string {
	return "test LLM error"
}

type capturingLLM struct {
	req *llm.Request
}

func (c *capturingLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	c.req = &req
	return llm.Response{Message: "ok"}, nil
}

type fakeView struct {
	chat   *chat.Chat
	runErr error
}

func (f *fakeView) Chat() *chat.Chat {
	return f.chat
}

func (f *fakeView) Run(ctx context.Context) error {
	return f.runErr
}

type fakeTool struct {
	name string
}

func (f fakeTool) Name() string {
	return f.name
}

func (f fakeTool) Description() toolspkg.Descriptor {
	return toolspkg.Descriptor{Name: f.name}
}

func (f fakeTool) Execute(json.RawMessage) (toolspkg.ToolResult, error) {
	return toolspkg.ToolResult{}, nil
}

func testTools() []toolspkg.Tool {
	return []toolspkg.Tool{
		fakeTool{name: "tool1"},
		fakeTool{name: "tool2"},
		fakeTool{name: "tool3"},
		fakeTool{name: "tool4"},
	}
}

func TestNewHarness(t *testing.T) {
	tools := testTools()

	h := NewHarness(&stubLLM{}, tools)

	if h == nil {
		t.Fatal("NewHarness returned nil")
	}
	if h.adapter == nil {
		t.Fatal("adapter is nil")
	}
	if h.llm == nil {
		t.Fatal("llm is nil")
	}
	if len(h.tools) != 4 {
		t.Errorf("Expected 4 tools, got %d", len(h.tools))
	}
}

func TestHarnessHandleData(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}

	h := NewHarness(llmStub, tools)

	err := h.handleData(context.Background(), "test message")
	if err != nil {
		t.Fatalf("handleData returned error: %v", err)
	}

	if llmStub.req == nil {
		t.Fatal("NextMessage not called")
	}
	if len(llmStub.req.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(llmStub.req.Messages))
	}
	if llmStub.req.Messages[0].Content() != "test message" {
		t.Fatalf("message content = %q, want %q", llmStub.req.Messages[0].Content(), "test message")
	}
	if len(llmStub.req.Tools) != len(tools) {
		t.Fatalf("expected %d tool descriptors, got %d", len(tools), len(llmStub.req.Tools))
	}
	toolNames := make(map[string]bool)
	for _, t := range tools {
		toolNames[t.Name()] = true
	}
	for _, desc := range llmStub.req.Tools {
		if !toolNames[desc.Name] {
			t.Fatalf("unexpected tool descriptor: %s", desc.Name)
		}
	}

	msgs := h.adapter.Chat().Messages()
	if len(msgs) != 1 {
		t.Fatalf("expected 1 assistant message, got %d", len(msgs))
	}
	if msgs[0].Role != "assistant" {
		t.Fatalf("message role = %q, want %q", msgs[0].Role, "assistant")
	}
	if msgs[0].Content != "ok" {
		t.Fatalf("message content = %q, want %q", msgs[0].Content, "ok")
	}
}

func TestHarnessHandleExit(t *testing.T) {
	h := NewHarness(&stubLLM{}, nil)

	result, err := h.handleExit(context.Background(), nil, "")
	if err != nil {
		t.Errorf("handleExit returned error: %v", err)
	}
	if !result.ShouldQuit {
		t.Error("handleExit should return ShouldQuit=true")
	}
}

func TestHarnessHandleQuit(t *testing.T) {
	h := NewHarness(&stubLLM{}, nil)

	result, err := h.handleQuit(context.Background(), nil, "")
	if err != nil {
		t.Errorf("handleQuit returned error: %v", err)
	}
	if !result.ShouldQuit {
		t.Error("handleQuit should return ShouldQuit=true")
	}
}

func TestHarnessHandleHelp(t *testing.T) {
	h := NewHarness(&stubLLM{}, nil)

	result, err := h.handleHelp(context.Background(), nil, "")
	if err != nil {
		t.Errorf("handleHelp returned error: %v", err)
	}
	if result.ShouldQuit {
		t.Error("handleHelp should not return ShouldQuit=true")
	}
}

func TestHarnessHandleModel(t *testing.T) {
	h := NewHarness(&stubLLM{}, nil)

	result, err := h.handleModel(context.Background(), nil, "")
	if err != nil {
		t.Errorf("handleModel returned error: %v", err)
	}
	if result.ShouldQuit {
		t.Error("handleModel should not return ShouldQuit=true")
	}

	result, err = h.handleModel(context.Background(), nil, "gpt-4")
	if err != nil {
		t.Errorf("handleModel returned error: %v", err)
	}
	if result.ShouldQuit {
		t.Error("handleModel should not return ShouldQuit=true")
	}
}

func TestHarnessHandleCtrlC(t *testing.T) {
	h := NewHarness(&stubLLM{}, nil)

	result, err := h.handleCtrlC(context.Background(), nil, "")
	if err != nil {
		t.Errorf("handleCtrlC returned error: %v", err)
	}
	if !result.ShouldQuit {
		t.Error("handleCtrlC should return ShouldQuit=true")
	}
}

func TestHarnessStart(t *testing.T) {
	h := NewHarness(&stubLLM{}, nil)
	h.adapter = &fakeView{chat: chat.New()}

	err := h.Start(context.Background())
	if err != nil {
		t.Errorf("Start() returned error: %v", err)
	}
}

func TestHarnessStart_Error(t *testing.T) {
	h := NewHarness(&stubLLM{}, nil)
	h.adapter = &fakeView{chat: chat.New(), runErr: errTestLLM}

	err := h.Start(context.Background())
	if err != errTestLLM {
		t.Fatalf("Start() expected errTestLLM, got %v", err)
	}
}

func TestHarnessHandleData_Error(t *testing.T) {
	h := NewHarness(&errorLLM{}, nil)

	err := h.handleData(context.Background(), "test message")
	if err != errTestLLM {
		t.Fatalf("handleData expected errTestLLM, got %v", err)
	}
}
