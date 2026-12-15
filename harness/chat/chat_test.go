package chat

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var errTest = &testError{}

type testError struct{}

func (e *testError) Error() string {
	return "test error"
}

func newChat() *Chat {
	return New(nil)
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

func TestEmitter_FiresOnAddMessage(t *testing.T) {
	var got []Message
	c := New(func(m Message) {
		got = append(got, m)
	})

	c.AddMessage("user", "hello")

	require.Len(t, got, 1)
	require.Equal(t, "user", got[0].Role)
	require.Equal(t, "hello", got[0].Content)
}

func TestEmitter_FiresOnProcessInput(t *testing.T) {
	var got []Message
	c := New(func(m Message) {
		got = append(got, m)
	})

	_, err := c.ProcessInput(context.Background(), "hello")

	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "user", got[0].Role)
}

func TestEmitter_OrderPreserved(t *testing.T) {
	var got []string
	c := New(func(m Message) {
		got = append(got, m.Role+":"+m.Content)
	})

	c.AddMessage("user", "one")
	c.AddMessage("assistant", "two")
	c.AddMessage("system", "three")

	require.Equal(t, []string{"user:one", "assistant:two", "system:three"}, got)
}

func TestEmitter_NotAffectedByLaterMessages(t *testing.T) {
	var got []Message
	c := New(func(m Message) {
		got = append(got, m)
	})

	c.AddMessage("user", "first")
	c.AddMessage("assistant", "second")

	require.Equal(t, "first", got[0].Content)
	require.Equal(t, "second", got[1].Content)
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

func TestMessages(t *testing.T) {
	c := newChat()
	c.AddMessage("user", "msg1")
	c.AddMessage("assistant", "msg2")

	msgs := c.Messages()
	require.Len(t, msgs, 2)
	require.Equal(t, "user", msgs[0].Role)
	require.Equal(t, "assistant", msgs[1].Role)
}
