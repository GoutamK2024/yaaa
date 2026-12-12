package chat

import (
	"context"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	c := New()
	if c == nil {
		t.Fatal("New() returned nil")
	}
	if c.messages == nil {
		t.Fatal("messages is nil")
	}
	if c.controls == nil {
		t.Fatal("controls is nil")
	}
	if c.keyCombos == nil {
		t.Fatal("keyCombos is nil")
	}
}

func TestAddMessage(t *testing.T) {
	c := New()
	before := time.Now()
	c.AddMessage("user", "hello")
	after := time.Now()

	if len(c.messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(c.messages))
	}
	msg := c.messages[0]
	if msg.Role != "user" {
		t.Fatalf("Role = %q, want %q", msg.Role, "user")
	}
	if msg.Content != "hello" {
		t.Fatalf("Content = %q, want %q", msg.Content, "hello")
	}
	if msg.Timestamp.Before(before) || msg.Timestamp.After(after) {
		t.Fatalf("Timestamp out of range: %v", msg.Timestamp)
	}
}

func TestProcessInput_Empty(t *testing.T) {
	c := New()
	result, err := c.ProcessInput(context.Background(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ShouldQuit {
		t.Fatal("ShouldQuit should be false for empty input")
	}
	if len(c.messages) != 0 {
		t.Fatalf("expected no messages, got %d", len(c.messages))
	}
}

func TestProcessInput_Whitespace(t *testing.T) {
	c := New()
	result, err := c.ProcessInput(context.Background(), "   ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ShouldQuit {
		t.Fatal("ShouldQuit should be false for whitespace")
	}
	if len(c.messages) != 0 {
		t.Fatalf("expected no messages, got %d", len(c.messages))
	}
}

func TestProcessInput_PlainText(t *testing.T) {
	c := New()
	result, err := c.ProcessInput(context.Background(), "hello world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ShouldQuit {
		t.Fatal("ShouldQuit should be false")
	}
	if len(c.messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(c.messages))
	}
	if c.messages[0].Role != "user" {
		t.Fatalf("Role = %q, want %q", c.messages[0].Role, "user")
	}
	if c.messages[0].Content != "hello world" {
		t.Fatalf("Content = %q, want %q", c.messages[0].Content, "hello world")
	}
}

func TestProcessInput_WithDataHandler(t *testing.T) {
	c := New()
	var called bool
	c.RegisterData(func(ctx context.Context, msg string) error {
		called = true
		if msg != "test" {
			t.Fatalf("data handler got %q, want %q", msg, "test")
		}
		return nil
	})
	_, err := c.ProcessInput(context.Background(), "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("data handler not called")
	}
}

func TestProcessInput_DataHandlerError(t *testing.T) {
	c := New()
	c.RegisterData(func(ctx context.Context, msg string) error {
		return errTest
	})
	result, err := c.ProcessInput(context.Background(), "test")
	if err != errTest {
		t.Fatalf("expected errTest, got %v", err)
	}
	if result.ShouldQuit {
		t.Fatal("ShouldQuit should be false")
	}
}

var errTest = &testError{}

type testError struct{}

func (e *testError) Error() string {
	return "test error"
}

func TestProcessInput_UnknownCommand(t *testing.T) {
	c := New()
	result, err := c.ProcessInput(context.Background(), "/unknown")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ShouldQuit {
		t.Fatal("ShouldQuit should be false")
	}
	if len(c.messages) != 2 {
		t.Fatalf("expected 2 messages (user + system), got %d", len(c.messages))
	}
	if c.messages[0].Role != "user" {
		t.Fatalf("first message Role = %q, want %q", c.messages[0].Role, "user")
	}
	if c.messages[1].Role != "system" {
		t.Fatalf("second message Role = %q, want %q", c.messages[1].Role, "system")
	}
	if c.messages[1].Content != "Unknown command: /unknown" {
		t.Fatalf("system message = %q", c.messages[1].Content)
	}
}

func TestProcessInput_CommandWithArgs(t *testing.T) {
	c := New()
	var capturedArgs string
	c.RegisterControl("/test", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		capturedArgs = args
		return ControlResult{}, nil
	})
	result, err := c.ProcessInput(context.Background(), "/test some args")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ShouldQuit {
		t.Fatal("ShouldQuit should be false")
	}
	if capturedArgs != "some args" {
		t.Fatalf("args = %q, want %q", capturedArgs, "some args")
	}
}

func TestProcessInput_CommandCaseInsensitive(t *testing.T) {
	c := New()
	var called bool
	c.RegisterControl("/TEST", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		called = true
		return ControlResult{}, nil
	})
	_, err := c.ProcessInput(context.Background(), "/test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("control not called for lowercase command")
	}
}

func TestHandleCommand(t *testing.T) {
	c := New()
	c.RegisterControl("/cmd", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		return ControlResult{ShouldQuit: true}, nil
	})
	result, err := c.handleCommand(context.Background(), "/cmd args")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.ShouldQuit {
		t.Fatal("ShouldQuit should be true")
	}
}

func TestRegisterData(t *testing.T) {
	c := New()
	var called bool
	c.RegisterData(func(ctx context.Context, msg string) error {
		called = true
		return nil
	})
	_, err := c.ProcessInput(context.Background(), "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("RegisterData not called")
	}
}

func TestRegisterControl(t *testing.T) {
	c := New()
	var called bool
	c.RegisterControl("/cmd", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		called = true
		return ControlResult{}, nil
	})
	c.ProcessInput(context.Background(), "/cmd")
	if !called {
		t.Fatal("RegisterControl not called")
	}
}

func TestRegisterKeyCombo(t *testing.T) {
	c := New()
	c.RegisterKeyCombo(KeyCombo{Ctrl: true, Key: 'x'}, func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		return ControlResult{}, nil
	})
	if len(c.keyCombos) != 1 {
		t.Fatalf("expected 1 key combo, got %d", len(c.keyCombos))
	}
}

func TestMessages(t *testing.T) {
	c := New()
	c.AddMessage("user", "msg1")
	c.AddMessage("assistant", "msg2")
	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("len = %d, want 2", len(msgs))
	}
	if msgs[0].Role != "user" {
		t.Fatalf("first message Role = %q, want %q", msgs[0].Role, "user")
	}
	if msgs[1].Role != "assistant" {
		t.Fatalf("second message Role = %q, want %q", msgs[1].Role, "assistant")
	}
}

func TestInput_SetInput(t *testing.T) {
	c := New()
	c.SetInput("hello")
	if c.Input() != "hello" {
		t.Fatalf("Input() = %q, want %q", c.Input(), "hello")
	}
}

func TestInput_AppendInput(t *testing.T) {
	c := New()
	c.AppendInput("hel")
	c.AppendInput("lo")
	if c.Input() != "hello" {
		t.Fatalf("Input() = %q, want %q", c.Input(), "hello")
	}
}

func TestInput_Backspace(t *testing.T) {
	c := New()
	c.SetInput("hello")
	c.Backspace()
	if c.Input() != "hell" {
		t.Fatalf("Input() = %q, want %q", c.Input(), "hell")
	}
	c.Backspace()
	c.Backspace()
	c.Backspace()
	c.Backspace()
	if c.Input() != "" {
		t.Fatalf("Input() = %q, want empty after multiple backspace", c.Input())
	}
}

func TestInput_BackspaceEmpty(t *testing.T) {
	c := New()
	c.Backspace()
	if c.Input() != "" {
		t.Fatalf("Input() = %q, want empty", c.Input())
	}
}

func TestInput_ClearInput(t *testing.T) {
	c := New()
	c.SetInput("hello")
	c.ClearInput()
	if c.Input() != "" {
		t.Fatalf("Input() = %q, want empty", c.Input())
	}
}

func TestError(t *testing.T) {
	c := New()
	if c.Error() != nil {
		t.Fatalf("Error() = %v, want nil", c.Error())
	}
	c.SetError(errTest)
	if c.Error() != errTest {
		t.Fatalf("Error() = %v, want errTest", c.Error())
	}
	c.ClearError()
	if c.Error() != nil {
		t.Fatalf("Error() = %v, want nil after ClearError", c.Error())
	}
}

func TestNewView(t *testing.T) {
	c := New()
	v := c.NewView()
	if v == nil {
		t.Fatal("NewView() returned nil")
	}
	if v.Chat() != c {
		t.Fatal("NewView().Chat() != original chat")
	}
}
