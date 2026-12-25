package llm

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	toolspkg "github.com/GoutamK2024/yaaa/harness/tools"
)

type stubProvider struct {
	response      string
	options       ReasoningOptions
	optionsErr    error
	nextMessageFn func(ctx context.Context, req Request) (Response, error)
}

func (s stubProvider) NextMessage(ctx context.Context, req Request) (Response, error) {
	if s.nextMessageFn != nil {
		return s.nextMessageFn(ctx, req)
	}
	return Response{Message: s.response}, nil
}

func (s stubProvider) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func (s stubProvider) ReasoningOptions(ctx context.Context) (ReasoningOptions, error) {
	if s.optionsErr != nil {
		return ReasoningOptions{}, s.optionsErr
	}
	return s.options, nil
}

func TestNewClient_LoadsOptions(t *testing.T) {
	provider := &stubProvider{
		response: "ok",
		options: ReasoningOptions{
			Efforts: []ReasoningEffort{"low", "medium", "high"},
			Default: "medium",
		},
	}
	client, err := NewClient(context.Background(), provider, "")
	require.NoError(t, err)
	opts, err := client.Options()
	require.NoError(t, err)
	require.Equal(t, provider.options, opts)
	require.Empty(t, client.Effort())
}

func TestNewClient_OptionsError(t *testing.T) {
	provider := &stubProvider{
		optionsErr: errTest,
	}
	_, err := NewClient(context.Background(), provider, "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "test error")
}

func TestClient_Options_NoEfforts(t *testing.T) {
	provider := &stubProvider{
		options: ReasoningOptions{}, // empty efforts
	}
	client, err := NewClient(context.Background(), provider, "")
	require.NoError(t, err)

	_, err = client.Options()
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrNoReasoningOptions))
}

func TestClient_NextMessage_InjectsEffort(t *testing.T) {
	var capturedEffort ReasoningEffort
	provider := &stubProvider{
		response: "ok",
		options:  ReasoningOptions{Efforts: []ReasoningEffort{"low", "high"}},
		nextMessageFn: func(ctx context.Context, req Request) (Response, error) {
			capturedEffort = req.ReasoningEffort
			return Response{Message: "ok"}, nil
		},
	}
	client, err := NewClient(context.Background(), provider, "")
	require.NoError(t, err)

	client.SetEffort("high")
	resp, err := client.NextMessage(context.Background(), []Message{NewUserMessage("test")}, nil)
	require.NoError(t, err)
	require.Equal(t, "ok", resp.Message)
	require.Equal(t, ReasoningEffort("high"), capturedEffort)
}

func TestClient_NextMessage_EmptyEffort(t *testing.T) {
	var capturedEffort ReasoningEffort
	provider := &stubProvider{
		response: "ok",
		options:  ReasoningOptions{Efforts: []ReasoningEffort{"low", "high"}},
		nextMessageFn: func(ctx context.Context, req Request) (Response, error) {
			capturedEffort = req.ReasoningEffort
			return Response{Message: "ok"}, nil
		},
	}
	client, err := NewClient(context.Background(), provider, "")
	require.NoError(t, err)

	_, err = client.NextMessage(context.Background(), []Message{NewUserMessage("test")}, nil)
	require.NoError(t, err)
	require.Empty(t, capturedEffort)
}

func TestClient_SetEffort(t *testing.T) {
	provider := &stubProvider{
		options: ReasoningOptions{Efforts: []ReasoningEffort{"low", "high"}},
	}
	client, err := NewClient(context.Background(), provider, "")
	require.NoError(t, err)

	require.Empty(t, client.Effort())
	client.SetEffort("high")
	require.Equal(t, ReasoningEffort("high"), client.Effort())
	client.SetEffort(ReasoningEffortOff)
	require.Equal(t, ReasoningEffortOff, client.Effort())
}

func TestClient_Options(t *testing.T) {
	opts := ReasoningOptions{
		Efforts: []ReasoningEffort{"low", "medium", "high", ReasoningEffortOff},
		Default: "medium",
	}
	provider := &stubProvider{options: opts}
	client, err := NewClient(context.Background(), provider, "")
	require.NoError(t, err)

	gotOpts, err := client.Options()
	require.NoError(t, err)
	require.Equal(t, opts, gotOpts)
}

func TestClient_NextMessage_WithTools(t *testing.T) {
	var capturedTools []toolspkg.Descriptor
	provider := &stubProvider{
		response: "ok",
		options:  ReasoningOptions{},
		nextMessageFn: func(ctx context.Context, req Request) (Response, error) {
			capturedTools = req.Tools
			return Response{Message: "ok"}, nil
		},
	}
	client, err := NewClient(context.Background(), provider, "")
	require.NoError(t, err)

	tools := []toolspkg.Descriptor{{Name: "tool1"}, {Name: "tool2"}}
	_, err = client.NextMessage(context.Background(), []Message{NewUserMessage("test")}, tools)
	require.NoError(t, err)
	require.Len(t, capturedTools, 2)
	require.Equal(t, "tool1", capturedTools[0].Name)
	require.Equal(t, "tool2", capturedTools[1].Name)
}

func TestClient_NextMessage_SystemPromptPrepended(t *testing.T) {
	var capturedMessages []Message
	provider := &stubProvider{
		response: "ok",
		options:  ReasoningOptions{Efforts: []ReasoningEffort{"low"}},
		nextMessageFn: func(ctx context.Context, req Request) (Response, error) {
			capturedMessages = req.Messages
			return Response{Message: "ok"}, nil
		},
	}
	client, err := NewClient(context.Background(), provider, "system prompt text")
	require.NoError(t, err)

	_, err = client.NextMessage(context.Background(), []Message{NewUserMessage("user message")}, nil)
	require.NoError(t, err)

	require.Len(t, capturedMessages, 2)
	require.IsType(t, &SystemMessage{}, capturedMessages[0])
	require.Equal(t, "system prompt text", capturedMessages[0].Content())
	require.IsType(t, &UserMessage{}, capturedMessages[1])
	require.Equal(t, "user message", capturedMessages[1].Content())
}

var errTest = &testError{}

type testError struct{}

func (e *testError) Error() string {
	return "test error"
}
