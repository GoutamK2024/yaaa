package harness

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
)

type stubLLM struct{}

func (stubLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{Message: "This is a stub response."}, nil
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
	req      *llm.Request
	requests []llm.Request
}

func (c *capturingLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	c.req = &req
	c.requests = append(c.requests, req)
	return llm.Response{Message: "ok"}, nil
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

func testRegistry() *toolspkg.Registry {
	registry := toolspkg.NewRegistry()
	for _, name := range []string{"tool1", "tool2", "tool3", "tool4"} {
		_ = registry.Register(fakeTool{name: name})
	}
	return registry
}

func newHarnessWithRegistry(llm llm.LLM, registry *toolspkg.Registry) *Harness {
	return NewHarness(chat.New(func(c *chat.Chat) chat.ViewRunner {
		return chat.NewView(c)
	}), llm, registry)
}

func newHarnessWithStub(registry *toolspkg.Registry) *Harness {
	return newHarnessWithRegistry(&stubLLM{}, registry)
}

func TestNewHarness_NotNil(t *testing.T) {
	h := newHarnessWithStub(testRegistry())
	require.NotNil(t, h)
}

func TestNewHarness_LLMNotNil(t *testing.T) {
	h := newHarnessWithStub(testRegistry())
	require.NotNil(t, h.llm)
}

func TestNewHarness_ToolsRegistered(t *testing.T) {
	h := newHarnessWithStub(testRegistry())
	require.Len(t, h.registry.GetAllDescriptors(), 4)
}

func TestHarnessHandleData_NoError(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)
}

func TestHarnessHandleData_NextMessageCalled(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.NotNil(t, llmStub.req)
}

func TestHarnessHandleData_SingleMessage(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Len(t, llmStub.req.Messages, 1)
}

func TestHarnessHandleData_MessageContent(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Equal(t, "test message", llmStub.req.Messages[0].Content())
}

func TestHarnessHandleData_ToolDescriptorsCount(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Len(t, llmStub.req.Tools, len(registry.GetAllDescriptors()))
}

func TestHarnessHandleData_ToolDescriptorsMatch(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	toolNames := make(map[string]bool)
	for _, desc := range registry.GetAllDescriptors() {
		toolNames[desc.Name] = true
	}
	for _, desc := range llmStub.req.Tools {
		assert.True(t, toolNames[desc.Name], "unexpected tool descriptor: %s", desc.Name)
	}
}

func TestHarnessHandleData_AssistantMessageAdded(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Len(t, msgs, 1)
}

func TestHarnessHandleData_AssistantMessageRole(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Equal(t, "assistant", msgs[0].Role)
}

func TestHarnessHandleData_AssistantMessageContent(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Equal(t, "ok", msgs[0].Content)
}

func TestHarnessHandleExit_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry())

	result, err := h.handleExit(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleQuit_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry())

	result, err := h.handleQuit(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleHelp_NoQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry())
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleHelp(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleModel_NoQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry())
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleModel(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleModel_WithModel_NoQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry())
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleModel(context.Background(), c, "gpt-4")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleCtrlC_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry())

	result, err := h.handleCtrlC(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestNewHarness_HandlersRegistered(t *testing.T) {
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	NewHarness(c, &stubLLM{}, testRegistry())

	result, err := c.ProcessInput(context.Background(), "/quit")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleData_Error(t *testing.T) {
	h := newHarnessWithRegistry(&errorLLM{}, testRegistry())

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.Equal(t, errTestLLM, err)
}

func TestHarnessHandleData_MultiTurnHistory(t *testing.T) {
	registry := testRegistry()
	llmStub := &capturingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	h.handleData(context.Background(), c, "first")
	h.handleData(context.Background(), c, "second")

	require.Len(t, llmStub.requests, 2)

	firstReq := llmStub.requests[0]
	require.Len(t, firstReq.Messages, 1)
	require.Equal(t, "first", firstReq.Messages[0].Content())

	secondReq := llmStub.requests[1]
	require.Len(t, secondReq.Messages, 3)
	require.Equal(t, "first", secondReq.Messages[0].Content())
	require.Equal(t, "ok", secondReq.Messages[1].Content())
	require.Equal(t, "second", secondReq.Messages[2].Content())
}

func TestHarnessHandleData_HistoryNotUpdatedOnError(t *testing.T) {
	registry := testRegistry()
	llmStub := &errorOnSecondLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	h.handleData(context.Background(), c, "first")
	_ = h.handleData(context.Background(), c, "fail")

	require.Len(t, llmStub.requests, 2)
	firstReq := llmStub.requests[0]
	require.Len(t, firstReq.Messages, 1)

	secondReq := llmStub.requests[1]
	require.Len(t, secondReq.Messages, 3)
	require.Equal(t, "first", secondReq.Messages[0].Content())
	require.Equal(t, "ok", secondReq.Messages[1].Content())
	require.Equal(t, "fail", secondReq.Messages[2].Content())

	require.Len(t, h.memory.AllMessages(), 2)
}

type errorOnSecondLLM struct {
	callCount int
	requests  []llm.Request
}

func (e *errorOnSecondLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	e.callCount++
	e.requests = append(e.requests, req)
	if e.callCount == 2 {
		return llm.Response{}, errTestLLM
	}
	return llm.Response{Message: "ok"}, nil
}

type toolCallingLLM struct {
	callCount int
	requests  []llm.Request
	toolName  string
}

func (t *toolCallingLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	t.callCount++
	t.requests = append(t.requests, req)
	if t.callCount == 1 {
		name := t.toolName
		if name == "" {
			name = "tool1"
		}
		return llm.Response{
			Message: "I'll use a tool",
			ToolCalls: []llm.ToolCall{{
				Name:      name,
				CallID:    "call-1",
				Arguments: json.RawMessage(`{}`),
			}},
		}, nil
	}
	return llm.Response{Message: "Tool result processed"}, nil
}

type multiToolCallingLLM struct {
	callCount int
	requests  []llm.Request
}

func (m *multiToolCallingLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	m.callCount++
	m.requests = append(m.requests, req)
	switch m.callCount {
	case 1:
		return llm.Response{
			Message: "First tool call",
			ToolCalls: []llm.ToolCall{{
				Name:      "tool1",
				CallID:    "call-1",
				Arguments: json.RawMessage(`{}`),
			}},
		}, nil
	case 2:
		return llm.Response{
			Message: "Second tool call",
			ToolCalls: []llm.ToolCall{{
				Name:      "tool2",
				CallID:    "call-2",
				Arguments: json.RawMessage(`{}`),
			}},
		}, nil
	case 3:
		return llm.Response{Message: "All done"}, nil
	default:
		return llm.Response{Message: "Unexpected call"}, nil
	}
}

func TestHarnessHandleData_MultipleToolCallRounds(t *testing.T) {
	registry := testRegistry()
	llmStub := &multiToolCallingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)
	require.Equal(t, 3, llmStub.callCount)
	require.Len(t, llmStub.requests, 3)

	firstReq := llmStub.requests[0]
	require.Len(t, firstReq.Messages, 1)

	secondReq := llmStub.requests[1]
	require.Len(t, secondReq.Messages, 3)
	require.Equal(t, "test message", secondReq.Messages[0].Content())
	require.Equal(t, "First tool call", secondReq.Messages[1].Content())
	require.Equal(t, llm.CallID("call-1"), secondReq.Messages[2].(*llm.ToolMessage).CallID())

	thirdReq := llmStub.requests[2]
	require.Len(t, thirdReq.Messages, 5)
	require.Equal(t, "test message", thirdReq.Messages[0].Content())
	require.Equal(t, "First tool call", thirdReq.Messages[1].Content())
	require.Equal(t, llm.CallID("call-1"), thirdReq.Messages[2].(*llm.ToolMessage).CallID())
	require.Equal(t, "Second tool call", thirdReq.Messages[3].Content())
	require.Equal(t, llm.CallID("call-2"), thirdReq.Messages[4].(*llm.ToolMessage).CallID())

	msgs := c.Messages()
	require.Len(t, msgs, 1)
	require.Equal(t, "All done", msgs[0].Content)
}

func TestHarnessHandleData_ToolCallExecuted(t *testing.T) {
	registry := testRegistry()
	llmStub := &toolCallingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)
	require.Equal(t, 2, llmStub.callCount)
	require.Len(t, llmStub.requests, 2)

	firstReq := llmStub.requests[0]
	require.Len(t, firstReq.Messages, 1)

	secondReq := llmStub.requests[1]
	require.Len(t, secondReq.Messages, 3)
	require.Equal(t, "test message", secondReq.Messages[0].Content())
	require.Equal(t, "I'll use a tool", secondReq.Messages[1].Content())
	require.Equal(t, llm.CallID("call-1"), secondReq.Messages[2].(*llm.ToolMessage).CallID())

	msgs := c.Messages()
	require.Len(t, msgs, 1)
	require.Equal(t, "Tool result processed", msgs[0].Content)
}

func TestHarnessHandleData_UnknownToolReturnsError(t *testing.T) {
	registry := testRegistry()
	llmStub := &toolCallingLLM{toolName: "unknown-tool"}
	llmStub.callCount = 0
	llmStub.requests = nil

	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)

	secondReq := llmStub.requests[1]
	toolMsg := secondReq.Messages[2].(*llm.ToolMessage)
	require.Contains(t, toolMsg.Content(), "tool not found")
}

type errorTool struct {
	name string
}

func (e errorTool) Name() string {
	return e.name
}

func (e errorTool) Description() toolspkg.Descriptor {
	return toolspkg.Descriptor{Name: e.name}
}

func (e errorTool) Execute(json.RawMessage) (toolspkg.ToolResult, error) {
	return toolspkg.ToolResult{}, errTestLLM
}

func TestHarnessHandleData_ToolExecutionError(t *testing.T) {
	registry := toolspkg.NewRegistry()
	_ = registry.Register(errorTool{name: "tool1"})

	llmStub := &toolCallingLLM{}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)

	secondReq := llmStub.requests[1]
	toolMsg := secondReq.Messages[2].(*llm.ToolMessage)
	require.Contains(t, toolMsg.Content(), "tool execution error")
}
