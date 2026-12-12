package harness

import (
	"context"
	"testing"

	"ai_agent/harness/llm"
	"ai_agent/tool"
)

type stubLLM struct{}

func (stubLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{
		Message: "This is a stub response.",
	}, nil
}

func TestNewHarness(t *testing.T) {
	registry := tool.NewDefaultRegistry()
	tools := registry.GetAll()

	h := NewHarness(&stubLLM{}, tools)

	// Debug: print immediately after creation
	t.Logf("Immediately after NewHarness: h.llm type: %T, value: %v, ptr: %p", h.llm, h.llm, h.llm)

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
	h := NewHarness(&stubLLM{}, nil)

	err := h.handleData(context.Background(), "test message")
	if err != nil {
		t.Errorf("handleData returned error: %v", err)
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

	// Test with empty args
	result, err := h.handleModel(context.Background(), nil, "")
	if err != nil {
		t.Errorf("handleModel returned error: %v", err)
	}
	if result.ShouldQuit {
		t.Error("handleModel should not return ShouldQuit=true")
	}

	// Test with args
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
	// Skip Run test in CI environment without TTY
	t.Skip("Skipping Run test in CI environment")
	err := h.Start(context.Background())
	if err != nil {
		t.Errorf("Start() returned error: %v", err)
	}
}

func TestStart(t *testing.T) {
	t.Skip("Skipping Start test in CI environment")
	err := Start(context.Background(), &stubLLM{}, nil)
	if err != nil {
		t.Errorf("Start() returned error: %v", err)
	}
}
