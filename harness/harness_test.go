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

type stubLLM struct {
	response string
}

func (s stubLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{Message: s.response}, nil
}

func (s stubLLM) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

type errorLLM struct {
	err error
}

func (e errorLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{}, e.err
}

func (e errorLLM) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

var errTestLLM = &testLLMError{}

type testLLMError struct{}

func (e *testLLMError) Error() string {
	return "test LLM error"
}

type capturingLLM struct {
	response string
	req      *llm.Request
	requests []llm.Request
}

func (c *capturingLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	c.req = &req
	c.requests = append(c.requests, req)
	return llm.Response{Message: c.response}, nil
}

func (c *capturingLLM) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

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

func testRegistry(toolNames ...string) *toolspkg.Registry {
	registry := toolspkg.NewRegistry()
	for _, name := range toolNames {
		_ = registry.Register(fakeTool{name: name})
	}
	return registry
}

func newHarnessWithRegistry(llm llm.LLM, registry *toolspkg.Registry) *Harness {
	return NewHarness(chat.New(func(c *chat.Chat) chat.ViewRunner {
		return chat.NewView(c)
	}), llm, registry)
}

func newHarnessWithStub(registry *toolspkg.Registry, response string) *Harness {
	return newHarnessWithRegistry(&stubLLM{response: response}, registry)
}

func defaultToolNames() []string {
	return []string{"tool1", "tool2", "tool3", "tool4"}
}

func TestNewHarness_NotNil(t *testing.T) {
	h := newHarnessWithStub(testRegistry(defaultToolNames()...), "stub response")
	require.NotNil(t, h)
}

func TestNewHarness_LLMNotNil(t *testing.T) {
	h := newHarnessWithStub(testRegistry(defaultToolNames()...), "stub response")
	require.NotNil(t, h.llm)
}

func TestNewHarness_ToolsRegistered(t *testing.T) {
	toolNames := defaultToolNames()
	h := newHarnessWithStub(testRegistry(toolNames...), "stub response")
	require.Len(t, h.registry.GetAllDescriptors(), len(toolNames))
}

func TestHarnessHandleData_NoError(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: "ok"}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)
}

func TestHarnessHandleData_NextMessageCalled(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: "ok"}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.NotNil(t, llmStub.req)
}

func TestHarnessHandleData_SingleMessage(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: "ok"}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Len(t, llmStub.req.Messages, 1)
}

func TestHarnessHandleData_MessageContent(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: "ok"}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Equal(t, "test message", llmStub.req.Messages[0].Content())
}

func TestHarnessHandleData_ToolDescriptorsCount(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: "ok"}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	require.Len(t, llmStub.req.Tools, len(registry.GetAllDescriptors()))
}

func TestHarnessHandleData_ToolDescriptorsMatch(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: "ok"}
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
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: "ok"}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Len(t, msgs, 1)
}

func TestHarnessHandleData_AssistantMessageRole(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: "ok"}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Equal(t, "assistant", msgs[0].Role)
}

func TestHarnessHandleData_AssistantMessageContent(t *testing.T) {
	expectedResponse := "ok"
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingLLM{response: expectedResponse}
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Equal(t, expectedResponse, msgs[0].Content)
}

func TestHarnessHandleExit_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry(defaultToolNames()...), "stub response")

	result, err := h.handleExit(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleQuit_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry(defaultToolNames()...), "stub response")

	result, err := h.handleQuit(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleHelp_NoQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry(defaultToolNames()...), "stub response")
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleHelp(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleModel_NoQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry(defaultToolNames()...), "stub response")
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleModel(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleModel_WithModel_NoQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry(defaultToolNames()...), "stub response")
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })

	result, err := h.handleModel(context.Background(), c, "gpt-4")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleCtrlC_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(testRegistry(defaultToolNames()...), "stub response")

	result, err := h.handleCtrlC(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestNewHarness_HandlersRegistered(t *testing.T) {
	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	NewHarness(c, &stubLLM{response: "stub response"}, testRegistry(defaultToolNames()...))

	result, err := c.ProcessInput(context.Background(), "/quit")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleData_Error(t *testing.T) {
	h := newHarnessWithRegistry(&errorLLM{err: errTestLLM}, testRegistry(defaultToolNames()...))

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.Equal(t, errTestLLM, err)
}

func TestHarnessHandleData_MultiTurnHistory(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	expectedResponse := "ok"
	llmStub := &capturingLLM{response: expectedResponse}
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
	require.Equal(t, expectedResponse, secondReq.Messages[1].Content())
	require.Equal(t, "second", secondReq.Messages[2].Content())
}

func TestHarnessHandleData_HistoryNotUpdatedOnError(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	expectedResponse := "ok"
	llmStub := &errorOnSecondLLM{response: expectedResponse}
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
	require.Equal(t, expectedResponse, secondReq.Messages[1].Content())
	require.Equal(t, "fail", secondReq.Messages[2].Content())

	require.Len(t, h.memory.AllMessages(), 2)
}

type errorOnSecondLLM struct {
	callCount int
	requests  []llm.Request
	response  string
}

func (e *errorOnSecondLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	e.callCount++
	e.requests = append(e.requests, req)
	if e.callCount == 2 {
		return llm.Response{}, errTestLLM
	}
	return llm.Response{Message: e.response}, nil
}

func (e *errorOnSecondLLM) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

type toolCallingLLM struct {
	callCount     int
	requests      []llm.Request
	toolName      string
	assistantMsg  string
	toolResultMsg string
	callID        string
	toolArgs      string
}

func newToolCallingLLM(toolName, assistantMsg, toolResultMsg, callID, toolArgs string) *toolCallingLLM {
	return &toolCallingLLM{
		toolName:      toolName,
		assistantMsg:  assistantMsg,
		toolResultMsg: toolResultMsg,
		callID:        callID,
		toolArgs:      toolArgs,
	}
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
			Message: t.assistantMsg,
			ToolCalls: []llm.ToolCall{{
				Name:      name,
				CallID:    llm.CallID(t.callID),
				Arguments: json.RawMessage(t.toolArgs),
			}},
		}, nil
	}
	return llm.Response{Message: t.toolResultMsg}, nil
}

func (t *toolCallingLLM) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

type multiToolCallingLLM struct {
	callCount int
	requests  []llm.Request
	rounds    []toolRound
}

type toolRound struct {
	toolName     string
	assistantMsg string
	callID       string
	toolArgs     string
}

func newMultiToolCallingLLM(rounds []toolRound) *multiToolCallingLLM {
	return &multiToolCallingLLM{
		rounds: rounds,
	}
}

func (m *multiToolCallingLLM) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	m.callCount++
	m.requests = append(m.requests, req)
	if m.callCount <= len(m.rounds) {
		r := m.rounds[m.callCount-1]
		return llm.Response{
			Message: r.assistantMsg,
			ToolCalls: []llm.ToolCall{{
				Name:      r.toolName,
				CallID:    llm.CallID(r.callID),
				Arguments: json.RawMessage(r.toolArgs),
			}},
		}, nil
	}
	return llm.Response{Message: "All done"}, nil
}

func (m *multiToolCallingLLM) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func TestHarnessHandleData_MultipleToolCallRounds(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	rounds := []toolRound{
		{toolName: "tool1", assistantMsg: "First tool call", callID: "call-1", toolArgs: `{}`},
		{toolName: "tool2", assistantMsg: "Second tool call", callID: "call-2", toolArgs: `{}`},
	}
	llmStub := newMultiToolCallingLLM(rounds)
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
	require.Equal(t, rounds[0].assistantMsg, secondReq.Messages[1].Content())
	require.Equal(t, llm.CallID(rounds[0].callID), secondReq.Messages[2].(*llm.ToolMessage).CallID())

	thirdReq := llmStub.requests[2]
	require.Len(t, thirdReq.Messages, 5)
	require.Equal(t, "test message", thirdReq.Messages[0].Content())
	require.Equal(t, rounds[0].assistantMsg, thirdReq.Messages[1].Content())
	require.Equal(t, llm.CallID(rounds[0].callID), thirdReq.Messages[2].(*llm.ToolMessage).CallID())
	require.Equal(t, rounds[1].assistantMsg, thirdReq.Messages[3].Content())
	require.Equal(t, llm.CallID(rounds[1].callID), thirdReq.Messages[4].(*llm.ToolMessage).CallID())

	msgs := c.Messages()
	require.Len(t, msgs, 7)
	require.Equal(t, "assistant", msgs[0].Role)
	require.Equal(t, "First tool call", msgs[0].Content)
	require.Equal(t, "tool-call", msgs[1].Role)
	require.Contains(t, msgs[1].Content, "tool1")
	require.Equal(t, "tool-result", msgs[2].Role)
	require.Contains(t, msgs[2].Content, "tool1:")
	require.Equal(t, "assistant", msgs[3].Role)
	require.Equal(t, "Second tool call", msgs[3].Content)
	require.Equal(t, "tool-call", msgs[4].Role)
	require.Contains(t, msgs[4].Content, "tool2")
	require.Equal(t, "tool-result", msgs[5].Role)
	require.Contains(t, msgs[5].Content, "tool2:")
	require.Equal(t, "assistant", msgs[6].Role)
	require.Equal(t, "All done", msgs[6].Content)
}

func TestHarnessHandleData_ToolCallExecuted(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	const toolName = "tool1"
	const assistantMsg = "I'll use a tool"
	const toolResultMsg = "Tool result processed"
	const callID = "call-1"
	const toolArgs = `{}`
	llmStub := newToolCallingLLM(toolName, assistantMsg, toolResultMsg, callID, toolArgs)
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
	require.Equal(t, assistantMsg, secondReq.Messages[1].Content())
	require.Equal(t, llm.CallID(callID), secondReq.Messages[2].(*llm.ToolMessage).CallID())

	msgs := c.Messages()
	require.Len(t, msgs, 4)
	require.Equal(t, "assistant", msgs[0].Role)
	require.Equal(t, assistantMsg, msgs[0].Content)
	require.Equal(t, "tool-call", msgs[1].Role)
	require.Contains(t, msgs[1].Content, toolName)
	require.Equal(t, "tool-result", msgs[2].Role)
	require.Contains(t, msgs[2].Content, toolName+":")
	require.Equal(t, "assistant", msgs[3].Role)
	require.Equal(t, toolResultMsg, msgs[3].Content)
}

func TestHarnessHandleData_UnknownToolReturnsError(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	const unknownTool = "unknown-tool"
	llmStub := newToolCallingLLM(unknownTool, "I'll use a tool", "Tool result processed", "call-1", `{}`)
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

	llmStub := newToolCallingLLM("tool1", "I'll use a tool", "Tool result processed", "call-1", `{}`)
	h := newHarnessWithRegistry(llmStub, registry)

	c := chat.New(func(c *chat.Chat) chat.ViewRunner { return chat.NewView(c) })
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)

	secondReq := llmStub.requests[1]
	toolMsg := secondReq.Messages[2].(*llm.ToolMessage)
	require.Contains(t, toolMsg.Content(), "tool execution error")
}
