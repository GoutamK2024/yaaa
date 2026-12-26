package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/GoutamK2024/yaaa/harness/chat"
	"github.com/GoutamK2024/yaaa/harness/llm"
	"github.com/GoutamK2024/yaaa/harness/tools"
	"github.com/GoutamK2024/yaaa/harness/tools/registry"
)

type stubProvider struct {
	response string
}

func (s stubProvider) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{Message: s.response}, nil
}

func (s stubProvider) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func (s stubProvider) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	return llm.ReasoningOptions{}, nil
}

type errorProvider struct {
	err error
}

func (e errorProvider) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{}, e.err
}

func (e errorProvider) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func (e errorProvider) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	return llm.ReasoningOptions{}, nil
}

type errorReasoningOptionsProvider struct {
	err error
}

func (e errorReasoningOptionsProvider) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{}, nil
}

func (e errorReasoningOptionsProvider) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func (e errorReasoningOptionsProvider) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	return llm.ReasoningOptions{}, e.err
}

var errTestLLM = &testLLMError{}

type testLLMError struct{}

func (e *testLLMError) Error() string {
	return "test LLM error"
}

type capturingProvider struct {
	response string
	req      *llm.Request
	requests []llm.Request
}

func (c *capturingProvider) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	c.req = &req
	c.requests = append(c.requests, req)
	return llm.Response{Message: c.response}, nil
}

func (c *capturingProvider) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func (c *capturingProvider) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	return llm.ReasoningOptions{}, nil
}

type fakeTool struct {
	name string
}

func (f fakeTool) Name() string {
	return f.name
}

func (f fakeTool) Description() tools.Descriptor {
	return tools.Descriptor{Name: f.name}
}

func (f fakeTool) Execute(json.RawMessage) (tools.ToolResult, error) {
	return tools.ToolResult{}, nil
}

func testRegistry(toolNames ...string) *registry.Registry {
	registry := registry.NewRegistry()
	for _, name := range toolNames {
		_ = registry.Register(fakeTool{name: name})
	}
	return registry
}

func newTestChat() *chat.Chat {
	return chat.New(nil)
}

type fakeSelectionUI struct {
	selectTitle   string
	selectOptions []string
	selectCurrent int
	selectChoice  string
	selectOK      bool
	selectErr     error
	called        bool
}

func (f *fakeSelectionUI) Select(ctx context.Context, title string, options []string, current int) (string, bool, error) {
	f.called = true
	f.selectTitle = title
	f.selectOptions = options
	f.selectCurrent = current
	return f.selectChoice, f.selectOK, f.selectErr
}

type fakeRunner struct {
	runErr error
}

func (f *fakeRunner) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return f.runErr
	}
}

func newHarnessWithRegistry(t *testing.T, provider llm.Provider, registry *registry.Registry) *Harness {
	return newHarnessWithRegistryAndPrompt(t, provider, registry, "")
}

func newHarnessWithRegistryAndPrompt(t *testing.T, provider llm.Provider, registry *registry.Registry, systemPrompt string) *Harness {
	c := newTestChat()
	selector := &fakeSelectionUI{}
	runner := &fakeRunner{}
	h, err := NewHarness(context.Background(), c, selector, runner, provider, registry, systemPrompt)
	require.NoError(t, err)
	return h
}

func newHarnessWithStub(t *testing.T, registry *registry.Registry, response string) *Harness {
	return newHarnessWithRegistryAndPrompt(t, &stubProvider{response: response}, registry, "")
}

func defaultToolNames() []string {
	return []string{"tool1", "tool2", "tool3", "tool4"}
}

func TestNewHarness_NotNil(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "stub response")
	require.NotNil(t, h)
}

func TestNewHarness_LLMNotNil(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "stub response")
	require.NotNil(t, h.llm)
}

func TestNewHarness_ToolsRegistered(t *testing.T) {
	toolNames := defaultToolNames()
	h := newHarnessWithStub(t, testRegistry(toolNames...), "stub response")
	require.Len(t, h.registry.GetAllDescriptors(), len(toolNames))
}

func TestNewHarness_ReasoningOptionsLoaded(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)
	_, _ = h.llm.Options()
}

func TestNewHarness_ReasoningOptionsError(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &errorReasoningOptionsProvider{err: fmt.Errorf("options error")}
	_, err := NewHarness(context.Background(), newTestChat(), &fakeSelectionUI{}, &fakeRunner{}, llmStub, registry, "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "options error")
}

func TestHarnessHandleData_NoError(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)
}

func TestHarnessHandleData_NextMessageCalled(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	h.handleData(context.Background(), c, "test message")

	require.NotNil(t, llmStub.req)
}

func TestHarnessHandleData_SingleMessage(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	h.handleData(context.Background(), c, "test message")

	require.Len(t, llmStub.req.Messages, 1)
}

func TestHarnessHandleData_MessageContent(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	h.handleData(context.Background(), c, "test message")

	require.Equal(t, "test message", llmStub.req.Messages[0].Content())
}

func TestHarnessHandleData_ToolDescriptorsCount(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	h.handleData(context.Background(), c, "test message")

	require.Len(t, llmStub.req.Tools, len(registry.GetAllDescriptors()))
}

func TestHarnessHandleData_ToolDescriptorsMatch(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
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
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Len(t, msgs, 1)
}

func TestHarnessHandleData_AssistantMessageRole(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Equal(t, "assistant", msgs[0].Role)
}

func TestHarnessHandleData_AssistantMessageContent(t *testing.T) {
	expectedResponse := "ok"
	registry := testRegistry(defaultToolNames()...)
	llmStub := &capturingProvider{response: expectedResponse}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	h.handleData(context.Background(), c, "test message")

	msgs := c.Messages()
	require.Equal(t, expectedResponse, msgs[0].Content)
}

func TestHarnessHandleExit_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "stub response")

	result, err := h.handleExit(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleQuit_ShouldQuit(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "stub response")

	result, err := h.handleQuit(context.Background(), nil, "")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleHelp_NoQuit(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "stub response")
	c := newTestChat()

	result, err := h.handleHelp(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleModel_NoQuit(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "stub response")
	c := newTestChat()

	result, err := h.handleModel(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestHarnessHandleModel_WithModel_NoQuit(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "stub response")
	c := newTestChat()

	result, err := h.handleModel(context.Background(), c, "gpt-4")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
}

func TestNewHarness_HandlersRegistered(t *testing.T) {
	c := newTestChat()
	selector := &fakeSelectionUI{}
	runner := &fakeRunner{}
	_, err := NewHarness(context.Background(), c, selector, runner, &stubProvider{response: "stub response"}, testRegistry(defaultToolNames()...), "")
	require.NoError(t, err)

	result, err := c.ProcessInput(context.Background(), "/quit")

	require.NoError(t, err)
	require.True(t, result.ShouldQuit)
}

func TestHarnessHandleData_Error(t *testing.T) {
	h := newHarnessWithRegistry(t, &errorProvider{err: errTestLLM}, testRegistry(defaultToolNames()...))

	c := newTestChat()
	err := h.handleData(context.Background(), c, "test message")

	require.Equal(t, errTestLLM, err)
}

func TestHarnessHandleData_MultiTurnHistory(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	expectedResponse := "ok"
	llmStub := &capturingProvider{response: expectedResponse}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()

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

type errorOnSecondProvider struct {
	callCount int
	requests  []llm.Request
	response  string
}

func (e *errorOnSecondProvider) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	e.callCount++
	e.requests = append(e.requests, req)
	if e.callCount == 2 {
		return llm.Response{}, errTestLLM
	}
	return llm.Response{Message: e.response}, nil
}

func (e *errorOnSecondProvider) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func (e *errorOnSecondProvider) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	return llm.ReasoningOptions{}, nil
}

type toolCallingProvider struct {
	callCount     int
	requests      []llm.Request
	toolName      string
	assistantMsg  string
	toolResultMsg string
	callID        string
	toolArgs      string
}

func newToolCallingProvider(toolName, assistantMsg, toolResultMsg, callID, toolArgs string) *toolCallingProvider {
	return &toolCallingProvider{
		toolName:      toolName,
		assistantMsg:  assistantMsg,
		toolResultMsg: toolResultMsg,
		callID:        callID,
		toolArgs:      toolArgs,
	}
}

func (t *toolCallingProvider) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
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

func (t *toolCallingProvider) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func (t *toolCallingProvider) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	return llm.ReasoningOptions{}, nil
}

type multiToolCallingProvider struct {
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

func newMultiToolCallingProvider(rounds []toolRound) *multiToolCallingProvider {
	return &multiToolCallingProvider{
		rounds: rounds,
	}
}

func (m *multiToolCallingProvider) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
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

func (m *multiToolCallingProvider) ContextWindow(ctx context.Context) (int, error) { return 0, nil }

func (m *multiToolCallingProvider) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	return llm.ReasoningOptions{}, nil
}

func TestHarnessHandleData_MultipleToolCallRounds(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	rounds := []toolRound{
		{toolName: "tool1", assistantMsg: "First tool call", callID: "call-1", toolArgs: `{}`},
		{toolName: "tool2", assistantMsg: "Second tool call", callID: "call-2", toolArgs: `{}`},
	}
	llmStub := newMultiToolCallingProvider(rounds)
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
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
	llmStub := newToolCallingProvider(toolName, assistantMsg, toolResultMsg, callID, toolArgs)
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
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

func TestHarnessHandleData_EmitsProgressively(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := newToolCallingProvider("tool1", "I'll use a tool", "Tool result processed", "call-1", `{}`)
	h := newHarnessWithRegistry(t, llmStub, registry)

	var emitted []chat.Message
	c := chat.New(func(m chat.Message) {
		emitted = append(emitted, m)
	})

	err := h.handleData(context.Background(), c, "test message")
	require.NoError(t, err)
	require.Len(t, emitted, 4)
	require.Equal(t, "assistant", emitted[0].Role)
	require.Equal(t, "tool-call", emitted[1].Role)
	require.Equal(t, "tool-result", emitted[2].Role)
	require.Equal(t, "assistant", emitted[3].Role)
	require.Equal(t, "Tool result processed", emitted[3].Content)
}

func TestHarnessHandleData_UnknownToolReturnsError(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	const unknownTool = "unknown-tool"
	llmStub := newToolCallingProvider(unknownTool, "I'll use a tool", "Tool result processed", "call-1", `{}`)
	llmStub.callCount = 0
	llmStub.requests = nil

	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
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

func (e errorTool) Description() tools.Descriptor {
	return tools.Descriptor{Name: e.name}
}

func (e errorTool) Execute(json.RawMessage) (tools.ToolResult, error) {
	return tools.ToolResult{}, errTestLLM
}

func TestHarnessHandleData_ToolExecutionError(t *testing.T) {
	registry := registry.NewRegistry()
	_ = registry.Register(errorTool{name: "tool1"})

	llmStub := newToolCallingProvider("tool1", "I'll use a tool", "Tool result processed", "call-1", `{}`)
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)

	secondReq := llmStub.requests[1]
	toolMsg := secondReq.Messages[2].(*llm.ToolMessage)
	require.Contains(t, toolMsg.Content(), "tool execution error")
}

func TestHarnessHandleVariants_NoReasoningSupport(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := &stubProvider{response: "ok"}
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	result, err := h.handleVariants(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	require.Len(t, c.Messages(), 1)
	require.Contains(t, c.Messages()[0].Content, "No reasoning variants available")
	// Selector should not be called when no reasoning options
	selector := h.selector.(*fakeSelectionUI)
	require.False(t, selector.called)
}

type reasoningProvider struct {
	*capturingProvider
	reasoningOpts llm.ReasoningOptions
}

func newReasoningProvider(opts llm.ReasoningOptions) *reasoningProvider {
	return &reasoningProvider{
		capturingProvider: &capturingProvider{response: "ok"},
		reasoningOpts:     opts,
	}
}

func (r *reasoningProvider) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	return r.reasoningOpts, nil
}

func TestHarnessHandleVariants_OpensSelection(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := newReasoningProvider(llm.ReasoningOptions{
		Efforts: []llm.ReasoningEffort{llm.ReasoningEffort("low"), llm.ReasoningEffort("medium"), llm.ReasoningEffort("high"), llm.ReasoningEffortOff},
		Default: llm.ReasoningEffort("medium"),
	})
	h := newHarnessWithRegistry(t, llmStub, registry)

	c := newTestChat()
	result, err := h.handleVariants(context.Background(), c, "")

	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	selector := h.selector.(*fakeSelectionUI)
	require.True(t, selector.called)
	require.Equal(t, "Select reasoning effort", selector.selectTitle)
	require.Equal(t, []string{"low", "medium", "high", "off"}, selector.selectOptions)
	require.Equal(t, 1, selector.selectCurrent) // default is "medium" at index 1
}

func TestHarnessHandleVariants_PreselectsCurrentEffort(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := newReasoningProvider(llm.ReasoningOptions{
		Efforts: []llm.ReasoningEffort{llm.ReasoningEffort("low"), llm.ReasoningEffort("medium"), llm.ReasoningEffort("high"), llm.ReasoningEffortOff},
		Default: llm.ReasoningEffort("medium"),
	})
	h := newHarnessWithRegistry(t, llmStub, registry)
	h.llm.SetEffort(llm.ReasoningEffort("high"))

	c := newTestChat()
	_, err := h.handleVariants(context.Background(), c, "")

	require.NoError(t, err)
	selector := h.selector.(*fakeSelectionUI)
	require.True(t, selector.called)
	require.Equal(t, 2, selector.selectCurrent) // "high" is at index 2
}

func TestHarnessHandleVariants_ConfirmSelectionSetsEffort(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := newReasoningProvider(llm.ReasoningOptions{
		Efforts: []llm.ReasoningEffort{llm.ReasoningEffort("low"), llm.ReasoningEffort("medium"), llm.ReasoningEffort("high"), llm.ReasoningEffortOff},
		Default: llm.ReasoningEffort("medium"),
	})
	h := newHarnessWithRegistry(t, llmStub, registry)
	selector := h.selector.(*fakeSelectionUI)
	selector.selectChoice = "high"
	selector.selectOK = true

	c := newTestChat()
	result, err := h.handleVariants(context.Background(), c, "")
	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	require.Equal(t, llm.ReasoningEffort("high"), h.llm.Effort())
	require.Len(t, c.Messages(), 1)
	require.Contains(t, c.Messages()[0].Content, "Reasoning effort set to: high")
}

func TestHarnessHandleVariants_ConfirmOffDisables(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := newReasoningProvider(llm.ReasoningOptions{
		Efforts: []llm.ReasoningEffort{llm.ReasoningEffort("low"), llm.ReasoningEffort("medium"), llm.ReasoningEffort("high"), llm.ReasoningEffortOff},
		Default: llm.ReasoningEffort("medium"),
	})
	h := newHarnessWithRegistry(t, llmStub, registry)
	selector := h.selector.(*fakeSelectionUI)
	selector.selectChoice = "off"
	selector.selectOK = true

	c := newTestChat()
	result, err := h.handleVariants(context.Background(), c, "")
	require.NoError(t, err)
	require.False(t, result.ShouldQuit)
	require.Equal(t, llm.ReasoningEffortOff, h.llm.Effort())
	require.Len(t, c.Messages(), 1)
	require.Contains(t, c.Messages()[0].Content, "Reasoning disabled")
}

func TestHarnessHandleVariants_SelectionError(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := newReasoningProvider(llm.ReasoningOptions{
		Efforts: []llm.ReasoningEffort{llm.ReasoningEffort("low"), llm.ReasoningEffort("high")},
		Default: llm.ReasoningEffort("low"),
	})
	h := newHarnessWithRegistry(t, llmStub, registry)
	selector := h.selector.(*fakeSelectionUI)
	selector.selectErr = fmt.Errorf("selection failed")

	c := newTestChat()
	_, err := h.handleVariants(context.Background(), c, "")
	require.NoError(t, err)
	require.Len(t, c.Messages(), 1)
	require.Contains(t, c.Messages()[0].Content, "selection failed")
}

func TestHarnessHandleVariants_EscCancelsNoChange(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := newReasoningProvider(llm.ReasoningOptions{
		Efforts: []llm.ReasoningEffort{llm.ReasoningEffort("low"), llm.ReasoningEffort("medium"), llm.ReasoningEffort("high"), llm.ReasoningEffortOff},
		Default: llm.ReasoningEffort("medium"),
	})
	h := newHarnessWithRegistry(t, llmStub, registry)
	h.llm.SetEffort(llm.ReasoningEffort("low"))
	selector := h.selector.(*fakeSelectionUI)
	selector.selectOK = false

	c := newTestChat()
	_, err := h.handleVariants(context.Background(), c, "")
	require.NoError(t, err)

	// Simulate user pressing Esc (selection canceled)
	require.Equal(t, llm.ReasoningEffort("low"), h.llm.Effort())
	require.Empty(t, c.Messages())
}

func TestHarnessHandleData_UsesReasoningEffort(t *testing.T) {
	registry := testRegistry(defaultToolNames()...)
	llmStub := newReasoningProvider(llm.ReasoningOptions{
		Efforts: []llm.ReasoningEffort{llm.ReasoningEffort("low"), llm.ReasoningEffort("medium"), llm.ReasoningEffort("high"), llm.ReasoningEffortOff},
		Default: llm.ReasoningEffort("medium"),
	})
	h := newHarnessWithRegistry(t, llmStub, registry)
	h.llm.SetEffort(llm.ReasoningEffort("high"))

	c := newTestChat()
	err := h.handleData(context.Background(), c, "test message")

	require.NoError(t, err)
	require.Len(t, llmStub.requests, 1)
	require.Equal(t, llm.ReasoningEffort("high"), llmStub.requests[0].ReasoningEffort)
}

func TestHarnessRun_ReturnsRunnerError(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "ok")
	h.runner = &fakeRunner{runErr: fmt.Errorf("run failed")}

	err := h.Run(context.Background())

	require.EqualError(t, err, "run failed")
}

func TestHarnessHandleCompaction_NoQuit(t *testing.T) {
	h := newHarnessWithStub(t, testRegistry(defaultToolNames()...), "ok")

	result, err := h.handleCompaction(context.Background(), newTestChat(), "")

	require.NoError(t, err)
	assert.False(t, result.ShouldQuit)
}

func TestHarnessHandleVariants_NilSelector(t *testing.T) {
	llmStub := newReasoningProvider(llm.ReasoningOptions{
		Efforts: []llm.ReasoningEffort{llm.ReasoningEffort("low"), llm.ReasoningEffort("high")},
		Default: llm.ReasoningEffort("low"),
	})
	h := newHarnessWithRegistry(t, llmStub, testRegistry(defaultToolNames()...))
	h.selector = nil
	c := newTestChat()

	_, err := h.handleVariants(context.Background(), c, "")

	require.NoError(t, err)
	require.Len(t, c.Messages(), 1)
	assert.Contains(t, c.Messages()[0].Content, "Selection UI unavailable")
}

func TestTruncateForDisplay_LongString(t *testing.T) {
	out := truncateForDisplay(strings.Repeat("a", maxToolResultDisplay+1))

	assert.Contains(t, out, "(truncated)")
}
