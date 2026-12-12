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

func testTools() []toolspkg.Tool {
	return []toolspkg.Tool{
		fakeTool{name: "tool1"},
		fakeTool{name: "tool2"},
		fakeTool{name: "tool3"},
		fakeTool{name: "tool4"},
	}
}

func newHarnessWithTools(llm llm.LLM, tools []toolspkg.Tool) *Harness {
	return NewHarness(chat.New(func(c *chat.Chat) chat.ViewRunner {
		return chat.NewView(c)
	}), llm, tools)
}

func newHarnessWithStub(tools []toolspkg.Tool) *Harness {
	return newHarnessWithTools(&stubLLM{}, tools)
}

func TestNewHarness_NotNil(t *testing.T) {
	h := newHarnessWithStub(testTools())
	require.NotNil(t, h)
}

func TestNewHarness_LLMNotNil(t *testing.T) {
	h := newHarnessWithStub(testTools())
	require.NotNil(t, h.llm)
}

func TestNewHarness_ToolsRegistered(t *testing.T) {
	h := newHarnessWithStub(testTools())
	require.Len(t, h.tools, 4)
}

func TestHarnessHandleData_NoError(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)
}

func TestHarnessHandleData_NextMessageCalled(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.NotNil(t, llmStub.req)
}

func TestHarnessHandleData_SingleMessage(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Len(t, llmStub.req.Messages, 1)
}

func TestHarnessHandleData_MessageContent(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Equal(t, "test message", llmStub.req.Messages[0].Content())
}

func TestHarnessHandleData_ToolDescriptorsCount(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Len(t, llmStub.req.Tools, len(tools))
}

func TestHarnessHandleData_ToolDescriptorsMatch(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	toolNames := make(map[string]bool)
	for _, t := range tools {
		toolNames[t.Name()] = true
	}
	for _, desc := range llmStub.req.Tools {
		assert.True(t, toolNames[desc.Name], "unexpected tool descriptor: %s", desc.Name)
	}
}

func TestHarnessHandleData_AssistantMessageAdded(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Len(t, msgs, 1)
}

func TestHarnessHandleData_AssistantMessageRole(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Equal(t, "assistant", msgs[0].Role)
}

func TestHarnessHandleData_AssistantMessageContent(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Equal(t, "ok", msgs[0].Content)
}

func TestHarnessHandleExit_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(nil)

	result, err := h.handleExit(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleQuit_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(nil)

	result, err := h.handleQuit(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleHelp_NoQuit(t *testing.T) {
	h := newHarnessWithStub(nil)
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleHelp(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleModel_NoQuit(t *testing.T) {
	h := newHarnessWithStub(nil)
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleModel(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleModel_WithModel_NoQuit(t *testing.T) {
	h := newHarnessWithStub(nil)
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleModel(context.Background(), c, "gpt-4")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleCtrlC_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(nil)

	result, err := h.handleCtrlC(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestNewHarness_HandlersRegistered(t *testing.T) {
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	NewHarness(c, &stubLLM{}, nil)

	result, err := c.ProcessInput(context.Background(), "/quit")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleData_Error(t *testing.T) {
	h := newHarnessWithTools(&errorLLM{}, nil)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.Equal(t, errTestLLM, err)
}

func TestHarnessHandleData_MultiTurnHistory(t *testing.T) {
	tools := testTools()
	llmStub := &capturingLLM{}
	h := newHarnessWithTools(llmStub, tools)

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
	tools := testTools()
	llmStub := &errorOnSecondLLM{}
	h := newHarnessWithTools(llmStub, tools)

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
