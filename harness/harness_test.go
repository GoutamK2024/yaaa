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
	req *llm.Request
}

func (c *capturingLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	c.req = &req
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
