package chat

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
)

var errTest = &testError{}

type testError struct{}

func (e *testError) Error() string {
	return "test error"
}

func newChat() *Chat {
	return New(func(c *Chat) ViewRunner { return NewView(c) })
}

func TestNew_NotNil(t *testing.T) {
	c := newChat()
	require.NotNil(t, c)
}

func TestNew_MessagesNotNil(t *testing.T) {
	c := newChat()
	require.NotNil(t, c.messages)
}

func TestNew_ControlsNotNil(t *testing.T) {
	c := newChat()
	require.NotNil(t, c.controls)
}

func TestNew_KeyCombosNotNil(t *testing.T) {
	c := newChat()
	require.NotNil(t, c.keyCombos)
}

func TestAddMessage(t *testing.T) {
	c := newChat()
	before := time.Now()
	c.AddMessage("user", "hello")
	after := time.Now()

	require.Len(t, c.messages, 1)
	msg := c.messages[0]
	require.Equal(t, "user", msg.Role)
	require.Equal(t, "hello", msg.Content)
	require.True(t, !msg.Timestamp.Before(before) && !msg.Timestamp.After(after))
}

func TestProcessInput_Empty(t *testing.T) {
	c := newChat()

	result, err := c.ProcessInput(context.Background(), "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	require.Empty(t, c.messages)
}

func TestProcessInput_Whitespace(t *testing.T) {
	c := newChat()

	result, err := c.ProcessInput(context.Background(), "   ")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	require.Empty(t, c.messages)
}

func TestProcessInput_PlainText(t *testing.T) {
	c := newChat()

	result, err := c.ProcessInput(context.Background(), "hello world")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	require.Len(t, c.messages, 1)
	require.Equal(t, "user", c.messages[0].Role)
	require.Equal(t, "hello world", c.messages[0].Content)
}

func TestProcessInput_WithDataHandler(t *testing.T) {
	c := newChat()
	var called bool
	c.RegisterData(func(ctx context.Context, c *Chat, msg string) error {
		called = true
		require.Equal(t, "test", msg)
		return nil
	})

	_, err := c.ProcessInput(context.Background(), "test")

	require.NoError(t, err)
	require.True(t, called)
}

func TestProcessInput_DataHandlerError(t *testing.T) {
	c := newChat()
	c.RegisterData(func(ctx context.Context, c *Chat, msg string) error {
		return errTest
	})

	result, err := c.ProcessInput(context.Background(), "test")

	require.Equal(t, errTest, err)
	require.False(t, result.ShouldQuit)
}

func TestProcessInput_UnknownCommand(t *testing.T) {
	c := newChat()

	result, err := c.ProcessInput(context.Background(), "/unknown")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	require.Len(t, c.messages, 2)
	require.Equal(t, "user", c.messages[0].Role)
	require.Equal(t, "system", c.messages[1].Role)
	require.Equal(t, "Unknown command: /unknown", c.messages[1].Content)
}

func TestProcessInput_CommandWithArgs(t *testing.T) {
	c := newChat()
	var capturedArgs string
	c.RegisterControl("/test", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		capturedArgs = args
		return ControlResult{}, nil
	})

	result, err := c.ProcessInput(context.Background(), "/test some args")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	require.Equal(t, "some args", capturedArgs)
}

func TestProcessInput_CommandCaseInsensitive(t *testing.T) {
	c := newChat()
	var called bool
	c.RegisterControl("/TEST", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		called = true
		return ControlResult{}, nil
	})

	_, err := c.ProcessInput(context.Background(), "/test")

	require.NoError(t, err)
	require.True(t, called)
}

func TestHandleCommand_ShouldQuit(t *testing.T) {
	c := newChat()
	c.RegisterControl("/cmd", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		return ControlResult{ShouldQuit: true}, nil
	})

	result, err := c.handleCommand(context.Background(), "/cmd args")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestRegisterData(t *testing.T) {
	c := newChat()
	var called bool
	c.RegisterData(func(ctx context.Context, c *Chat, msg string) error {
		called = true
		return nil
	})

	_, err := c.ProcessInput(context.Background(), "test")

	require.NoError(t, err)
	require.True(t, called)
}

func TestRegisterControl(t *testing.T) {
	c := newChat()
	var called bool
	c.RegisterControl("/cmd", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		called = true
		return ControlResult{}, nil
	})

	c.ProcessInput(context.Background(), "/cmd")
	require.True(t, called)
}

func TestRegisterKeyCombo(t *testing.T) {
	c := newChat()
	c.RegisterKeyCombo(KeyCombo{Ctrl: true, Key: 'x'}, func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		return ControlResult{}, nil
	})

	require.Len(t, c.keyCombos, 1)
}

func TestMessages(t *testing.T) {
	c := newChat()
	c.AddMessage("user", "msg1")
	c.AddMessage("assistant", "msg2")

	msgs := c.Messages()
	require.Len(t, msgs, 2)
	require.Equal(t, "user", msgs[0].Role)
	require.Equal(t, "assistant", msgs[1].Role)
}

func TestInput_SetInput(t *testing.T) {
	c := newChat()
	c.SetInput("hello")

	require.Equal(t, "hello", c.Input())
}

func TestInput_AppendInput(t *testing.T) {
	c := newChat()
	c.AppendInput("hel")
	c.AppendInput("lo")

	require.Equal(t, "hello", c.Input())
}

func TestInput_Backspace(t *testing.T) {
	c := newChat()
	c.SetInput("hello")
	c.Backspace()

	require.Equal(t, "hell", c.Input())
	c.Backspace()
	c.Backspace()
	c.Backspace()
	c.Backspace()
	require.Empty(t, c.Input())
}

func TestInput_BackspaceEmpty(t *testing.T) {
	c := newChat()
	c.Backspace()

	require.Empty(t, c.Input())
}

func TestInput_ClearInput(t *testing.T) {
	c := newChat()
	c.SetInput("hello")
	c.ClearInput()

	require.Empty(t, c.Input())
}

func TestError_InitiallyNil(t *testing.T) {
	c := newChat()

	require.Nil(t, c.Error())
}

func TestError_SetError(t *testing.T) {
	c := newChat()
	c.SetError(errTest)

	require.Equal(t, errTest, c.Error())
}

func TestError_ClearError(t *testing.T) {
	c := newChat()
	c.SetError(errTest)
	c.ClearError()

	require.Nil(t, c.Error())
}

func TestNew_ViewFactoryNotNil(t *testing.T) {
	c := newChat()
	require.NotNil(t, c.viewFactory)
}

func TestChat_Run_Success(t *testing.T) {
	c := newChat()
	c.viewFactory = func(chat *Chat) ViewRunner {
		v := NewView(chat)
		v.newProgram = func(tea.Model) (tea.Model, error) { return nil, nil }
		return v
	}

	require.NoError(t, c.Run(context.Background()))
}

func TestChat_Run_Error(t *testing.T) {
	c := newChat()
	c.viewFactory = func(chat *Chat) ViewRunner {
		v := NewView(chat)
		v.newProgram = func(tea.Model) (tea.Model, error) { return nil, errTest }
		return v
	}

	require.Equal(t, errTest, c.Run(context.Background()))
}
