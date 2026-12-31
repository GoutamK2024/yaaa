package sarvam

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/GoutamK2024/yaaa/harness/llm"
	toolspkg "github.com/GoutamK2024/yaaa/harness/tools"
)

func TestClient_NextMessage_SendsCorrectMethod(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "POST", r.Method)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_SendsCorrectPath(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "/v2/chat/completions", r.URL.Path)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_SendsAPIKeyHeader(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "test-key", r.Header.Get("api-subscription-key"))
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_SendsContentTypeJSON(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "application/json", r.Header.Get("Content-Type"))
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_SendsCorrectModel(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "sarvam-105b", req.Model)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_SendsDefaultMaxTokens(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, 8096, req.MaxTokens)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_MapsFinishReasonAndReasoningContent(t *testing.T) {
	response := plainTextResponse(`{"items":[]}`)
	response.Choices[0].FinishReason = "stop"
	response.Choices[0].Message.ReasoningContent = "internal reasoning"
	url := testServer(t, defaultHandler(t, testHandlerConfig{response: response}))
	client := New("test-key", WithBaseURL(url))

	resp, err := client.NextMessage(context.Background(), userRequest("compact"))

	require.NoError(t, err)
	assert.Equal(t, llm.FinishReasonStop, resp.FinishReason)
	assert.Equal(t, "stop", resp.RawFinishReason)
	assert.Equal(t, "internal reasoning", resp.ReasoningContent)
}

func TestNormalizeFinishReason(t *testing.T) {
	tests := []struct {
		name   string
		reason string
		want   llm.FinishReason
	}{
		{name: "stop", reason: "stop", want: llm.FinishReasonStop},
		{name: "length", reason: "length", want: llm.FinishReasonLength},
		{name: "max tokens alias", reason: "max_tokens", want: llm.FinishReasonLength},
		{name: "tool calls", reason: "tool_calls", want: llm.FinishReasonToolCalls},
		{name: "function call alias", reason: "function_call", want: llm.FinishReasonToolCalls},
		{name: "content filter", reason: "content_filter", want: llm.FinishReasonContentFilter},
		{name: "refusal", reason: "refusal", want: llm.FinishReasonRefusal},
		{name: "case and whitespace", reason: " STOP ", want: llm.FinishReasonStop},
		{name: "unknown", reason: "provider_specific", want: llm.FinishReasonUnknown},
		{name: "empty", reason: "", want: llm.FinishReasonUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, normalizeFinishReason(tt.reason))
		})
	}
}

func TestClient_NextMessage_WithMaxTokens_SendsConfiguredLimit(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, 8192, req.MaxTokens)
		},
	}))

	client := New("test-key", WithBaseURL(url), WithMaxTokens(8192))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_SendsUserMessage(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Len(t, req.Messages, 1)
			require.Equal(t, "user", req.Messages[0].Role)
			require.Equal(t, "hello", req.Messages[0].Content)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_OmitsToolsWhenNone(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Nil(t, req.Tools)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_ReturnsPlainTextResponse(t *testing.T) {
	expectedContent := "Hello! How can I help?"
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse(expectedContent),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.NoError(t, err)
	assert.Equal(t, expectedContent, resp.Message)
}

func TestClient_NextMessage_ReturnsEmptyToolCallsForPlainText(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.NoError(t, err)
	assert.Empty(t, resp.ToolCalls)
}

func TestClient_NextMessage_WithTools_SendsToolsArray(t *testing.T) {
	tools := []toolspkg.Descriptor{
		{Name: "get_weather", Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
	}
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.NotNil(t, req.Tools)
			require.Len(t, req.Tools, 1)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequestWithTools("What's the weather?", tools))
}

func TestClient_NextMessage_WithTools_SendsCorrectToolName(t *testing.T) {
	tools := []toolspkg.Descriptor{
		{Name: "get_weather", Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
	}
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "get_weather", req.Tools[0].Function.Name)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequestWithTools("What's the weather?", tools))
}

func TestClient_NextMessage_WithTools_SetsToolChoiceAuto(t *testing.T) {
	tools := []toolspkg.Descriptor{
		{Name: "get_weather", Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
	}
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "auto", req.ToolChoice)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequestWithTools("What's the weather?", tools))
}

func TestClient_NextMessage_ToolCallResponse_ReturnsEmptyMessage(t *testing.T) {
	const toolName = "get_weather"
	const callID = "call-123"
	const args = `{"city":"Mumbai"}`
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: toolCallResponse(toolName, callID, args),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequestWithTools("What's the weather in Mumbai?", []toolspkg.Descriptor{
		{Name: toolName, Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
	}))

	require.NoError(t, err)
	assert.Empty(t, resp.Message)
}

func TestClient_NextMessage_ToolCallResponse_ReturnsOneToolCall(t *testing.T) {
	const toolName = "get_weather"
	const callID = "call-123"
	const args = `{"city":"Mumbai"}`
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: toolCallResponse(toolName, callID, args),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequestWithTools("What's the weather in Mumbai?", []toolspkg.Descriptor{
		{Name: toolName, Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
	}))

	require.NoError(t, err)
	require.Len(t, resp.ToolCalls, 1)
}

func TestClient_NextMessage_ToolCallResponse_ReturnsCorrectToolName(t *testing.T) {
	const toolName = "get_weather"
	const callID = "call-123"
	const args = `{"city":"Mumbai"}`
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: toolCallResponse(toolName, callID, args),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequestWithTools("What's the weather in Mumbai?", []toolspkg.Descriptor{
		{Name: toolName, Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
	}))

	require.NoError(t, err)
	assert.Equal(t, toolName, resp.ToolCalls[0].Name)
}

func TestClient_NextMessage_ToolCallResponse_ReturnsCorrectCallID(t *testing.T) {
	const toolName = "get_weather"
	const callID = "call-123"
	const args = `{"city":"Mumbai"}`
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: toolCallResponse(toolName, callID, args),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequestWithTools("What's the weather in Mumbai?", []toolspkg.Descriptor{
		{Name: toolName, Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
	}))

	require.NoError(t, err)
	assert.Equal(t, llm.CallID(callID), resp.ToolCalls[0].CallID)
}

func TestClient_NextMessage_ToolCallResponse_ReturnsCorrectArguments(t *testing.T) {
	const toolName = "get_weather"
	const callID = "call-123"
	const args = `{"city":"Mumbai"}`
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: toolCallResponse(toolName, callID, args),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequestWithTools("What's the weather in Mumbai?", []toolspkg.Descriptor{
		{Name: toolName, Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
	}))

	require.NoError(t, err)
	assert.JSONEq(t, args, string(resp.ToolCalls[0].Arguments))
}

func TestClient_NextMessage_History_SendsUserMessage(t *testing.T) {
	userMsg := "Weather in Mumbai?"
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "user", req.Messages[0].Role)
			require.Equal(t, userMsg, req.Messages[0].Content)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), historyRequest(userMsg))
}

func TestClient_NextMessage_History_SendsAssistantMessageWithToolCalls(t *testing.T) {
	const toolName = "get_weather"
	const callID = "call-1"
	const args = `{"city":"Mumbai"}`
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "assistant", req.Messages[1].Role)
			require.Len(t, req.Messages[1].ToolCalls, 1)
			require.Equal(t, callID, req.Messages[1].ToolCalls[0].ID)
			require.Equal(t, "function", req.Messages[1].ToolCalls[0].Type)
			require.Equal(t, toolName, req.Messages[1].ToolCalls[0].Function.Name)
			require.Equal(t, args, req.Messages[1].ToolCalls[0].Function.Arguments)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), historyRequestWithToolCall(toolName, callID, args))
}

func TestClient_NextMessage_History_SendsToolMessage(t *testing.T) {
	const callID = "call-1"
	const toolResult = `{"temp":30}`
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "tool", req.Messages[2].Role)
			require.Equal(t, callID, req.Messages[2].ToolCallID)
			require.Equal(t, toolResult, req.Messages[2].Content)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), historyRequestWithToolResult(callID, toolResult))
}

func TestClient_NextMessage_History_ReturnsFinalResponse(t *testing.T) {
	expectedContent := "Hello! How can I help?"
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse(expectedContent),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), historyRequest("Weather in Mumbai?"))

	require.NoError(t, err)
	assert.Equal(t, expectedContent, resp.Message)
}

func TestClient_NextMessage_SystemMessage_SendsSystemRole(t *testing.T) {
	systemMsg := "You are a helpful assistant"
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "system", req.Messages[0].Role)
			require.Equal(t, systemMsg, req.Messages[0].Content)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), systemMessageRequest(systemMsg))
}

func TestClient_NextMessage_SystemMessage_SendsUserRoleAfterSystem(t *testing.T) {
	userMsg := "hello"
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello! How can I help?"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "user", req.Messages[1].Role)
			require.Equal(t, userMsg, req.Messages[1].Content)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), systemMessageRequest("You are a helpful assistant", userMsg))
}

func TestClient_NextMessage_SystemMessage_ReturnsResponse(t *testing.T) {
	expectedContent := "Hello! How can I help?"
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse(expectedContent),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), systemMessageRequest("You are a helpful assistant", "hello"))

	require.NoError(t, err)
	assert.Equal(t, expectedContent, resp.Message)
}

func TestClient_NextMessage_APIError_ReturnsError(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		statusCode: http.StatusUnauthorized,
		response:   apiErrorResponse("unauthorized", "Invalid API key"),
	}))

	client := New("bad-key", WithBaseURL(url))
	_, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestClient_NextMessage_APIError_ReturnsErrorMessage(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		statusCode: http.StatusUnauthorized,
		response:   apiErrorResponse("unauthorized", "Invalid API key"),
	}))

	client := New("bad-key", WithBaseURL(url))
	_, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Invalid API key")
}

func TestClient_NextMessage_Non2xxPlainText_ReturnsErrorWithStatus(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		statusCode: http.StatusInternalServerError,
		response:   chatResponse{},
	}))

	client := New("test-key", WithBaseURL(url))
	_, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestClient_NextMessage_EmptyChoices_ReturnsError(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: emptyChoicesResponse(),
	}))

	client := New("test-key", WithBaseURL(url))
	_, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no choices")
}

func TestClient_NextMessage_Non2xxValidJSONNoErrorField_ReturnsError(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		statusCode: http.StatusBadRequest,
		response:   chatResponse{},
	}))

	client := New("test-key", WithBaseURL(url))
	_, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "400")
}

type unknownMessage struct{}

func (unknownMessage) Content() string { return "" }

func TestClient_NextMessage_UnknownMessageType_ReturnsError(t *testing.T) {
	client := New("test-key")
	_, err := client.NextMessage(context.Background(), llm.Request{
		Messages: []llm.Message{unknownMessage{}},
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown message type")
}

func TestClient_NextMessage_ReturnsUsage(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponseWithUsage("ok", 11, 7, 18),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.NoError(t, err)
	assert.Equal(t, llm.Usage{PromptTokens: 11, CompletionTokens: 7, TotalTokens: 18}, resp.Usage)
}

func TestClient_NextMessage_UsageMissing_ReturnsZeroUsage(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("ok"),
	}))

	client := New("test-key", WithBaseURL(url))
	resp, err := client.NextMessage(context.Background(), userRequest("hello"))

	require.NoError(t, err)
	assert.Equal(t, llm.Usage{}, resp.Usage)
}

func TestClient_ContextWindow_SendsCorrectRequest(t *testing.T) {
	url := modelsServer(t, http.StatusOK, modelsListResponse("sarvam-105b", 128000), func(r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/v2/models", r.URL.Path)
		require.Equal(t, "test-key", r.Header.Get("api-subscription-key"))
	})

	client := New("test-key", WithBaseURL(url))
	_, _ = client.ContextWindow(context.Background())
}

func TestClient_ContextWindow_ReturnsConfiguredModelWindow(t *testing.T) {
	url := modelsServer(t, http.StatusOK, modelsListResponse("sarvam-105b", 128000), nil)

	client := New("test-key", WithBaseURL(url))
	window, err := client.ContextWindow(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 128000, window)
}

func TestClient_ContextWindow_ModelNotFound_ReturnsError(t *testing.T) {
	url := modelsServer(t, http.StatusOK, modelsListResponse("other-model", 32000), nil)

	client := New("test-key", WithBaseURL(url))
	_, err := client.ContextWindow(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "model not found")
}

func TestClient_ContextWindow_InvalidContextLength_ReturnsError(t *testing.T) {
	url := modelsServer(t, http.StatusOK, modelsListResponse("sarvam-105b", 0), nil)

	client := New("test-key", WithBaseURL(url))
	_, err := client.ContextWindow(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid context length")
}

func TestClient_ContextWindow_Non2xx_ReturnsError(t *testing.T) {
	url := modelsServer(t, http.StatusUnauthorized, map[string]any{"error": "unauthorized"}, nil)

	client := New("test-key", WithBaseURL(url))
	_, err := client.ContextWindow(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 401")
}

func TestClient_ContextWindow_BadJSON_ReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-json"))
	}))
	t.Cleanup(srv.Close)

	client := New("test-key", WithBaseURL(srv.URL))
	_, err := client.ContextWindow(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode response")
}

func TestClient_WithModel_SetsModel(t *testing.T) {
	client := New("test-key", WithModel("sarvam-105b-conversations"))
	assert.NotNil(t, client)
}

func TestClient_WithBaseURL_SetsBaseURL(t *testing.T) {
	client := New("test-key", WithBaseURL("https://custom.api"))
	assert.NotNil(t, client)
}

func TestClient_WithHTTPClient_SetsClient(t *testing.T) {
	customClient := &http.Client{Timeout: 10 * 60 * 1e9}
	client := New("test-key", WithHTTPClient(customClient))
	assert.NotNil(t, client)
}

type testHandlerConfig struct {
	response       chatResponse
	statusCode     int
	requestChecker func(*http.Request, *chatRequest)
}

func defaultHandler(t *testing.T, cfg testHandlerConfig) http.HandlerFunc {
	statusCode := cfg.statusCode
	if statusCode == 0 {
		statusCode = http.StatusOK
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)

		if cfg.requestChecker != nil {
			cfg.requestChecker(r, &req)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(cfg.response)
	}
}

func testServer(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv.URL
}

func plainTextResponse(content string) chatResponse {
	return chatResponse{
		Choices: []chatChoice{
			{
				Index: 0,
				Message: chatMessage{
					Role:    "assistant",
					Content: content,
				},
				FinishReason: "stop",
			},
		},
	}
}

func plainTextResponseWithUsage(content string, prompt, completion, total int) chatResponse {
	resp := plainTextResponse(content)
	resp.Usage = &chatUsage{PromptTokens: prompt, CompletionTokens: completion, TotalTokens: total}
	return resp
}

func toolCallResponse(toolName, callID, args string) chatResponse {
	return chatResponse{
		Choices: []chatChoice{
			{
				Index: 0,
				Message: chatMessage{
					Role:    "assistant",
					Content: "",
					ToolCalls: []chatToolCall{
						{
							ID:   callID,
							Type: "function",
							Function: chatFunctionCall{
								Name:      toolName,
								Arguments: args,
							},
						},
					},
				},
				FinishReason: "tool_calls",
			},
		},
	}
}

func apiErrorResponse(code string, message string) chatResponse {
	return chatResponse{
		Error: &apiError{
			Code:    code,
			Message: message,
		},
	}
}

func emptyChoicesResponse() chatResponse {
	return chatResponse{Choices: []chatChoice{}}
}

func modelsListResponse(modelID string, contextLength int) modelsResponse {
	return modelsResponse{Data: []modelObject{{ID: modelID, ContextLength: contextLength}}}
}

func modelsServer(t *testing.T, statusCode int, body any, requestChecker func(*http.Request)) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requestChecker != nil {
			requestChecker(r)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func userRequest(msg string) llm.Request {
	return llm.Request{
		Messages: []llm.Message{llm.NewUserMessage(msg)},
		Tools:    nil,
	}
}

func userRequestWithTools(msg string, tools []toolspkg.Descriptor) llm.Request {
	return llm.Request{
		Messages: []llm.Message{llm.NewUserMessage(msg)},
		Tools:    tools,
	}
}

func historyRequest(userMsg string) llm.Request {
	return llm.Request{
		Messages: []llm.Message{
			llm.NewUserMessage(userMsg),
			llm.NewAssistantMessage("I'll check", llm.ToolCall{
				Name:      "get_weather",
				CallID:    "call-1",
				Arguments: json.RawMessage(`{"city":"Mumbai"}`),
			}),
			llm.NewToolMessage(`{"temp":30}`, "call-1"),
		},
		Tools: []toolspkg.Descriptor{
			{Name: "get_weather", Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
		},
	}
}

func historyRequestWithToolCall(toolName, callID, args string) llm.Request {
	return llm.Request{
		Messages: []llm.Message{
			llm.NewUserMessage("Weather in Mumbai?"),
			llm.NewAssistantMessage("I'll check", llm.ToolCall{
				Name:      toolName,
				CallID:    llm.CallID(callID),
				Arguments: json.RawMessage(args),
			}),
			llm.NewToolMessage(`{"temp":30}`, llm.CallID(callID)),
		},
		Tools: []toolspkg.Descriptor{
			{Name: toolName, Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
		},
	}
}

func historyRequestWithToolResult(callID, toolResult string) llm.Request {
	return llm.Request{
		Messages: []llm.Message{
			llm.NewUserMessage("Weather in Mumbai?"),
			llm.NewAssistantMessage("I'll check", llm.ToolCall{
				Name:      "get_weather",
				CallID:    llm.CallID(callID),
				Arguments: json.RawMessage(`{"city":"Mumbai"}`),
			}),
			llm.NewToolMessage(toolResult, llm.CallID(callID)),
		},
		Tools: []toolspkg.Descriptor{
			{Name: "get_weather", Description: "Get weather", InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)},
		},
	}
}

func systemMessageRequest(systemMsg string, userMsg ...string) llm.Request {
	msgs := []llm.Message{llm.NewSystemMessage(systemMsg)}
	if len(userMsg) > 0 {
		msgs = append(msgs, llm.NewUserMessage(userMsg[0]))
	}
	return llm.Request{
		Messages: msgs,
	}
}

func modelsListResponseWithReasoning(modelID string, contextLength int, efforts []string, defaultEffort string, canDisable bool) modelsResponse {
	r := modelsResponse{Data: []modelObject{{ID: modelID, ContextLength: contextLength}}}
	if len(efforts) > 0 || canDisable {
		r.Data[0].Reasoning = &modelReasoning{
			Efforts:       efforts,
			DefaultEffort: defaultEffort,
			CanDisable:    canDisable,
		}
	}
	return r
}

func TestClient_ReasoningOptions_Success(t *testing.T) {
	url := modelsServer(t, http.StatusOK, modelsListResponseWithReasoning("sarvam-105b", 128000, []string{"low", "medium", "high"}, "medium", true), nil)

	client := New("test-key", WithBaseURL(url))
	opts, err := client.ReasoningOptions(context.Background())

	require.NoError(t, err)
	require.Len(t, opts.Efforts, 4)
	require.Equal(t, llm.ReasoningEffort("low"), opts.Efforts[0])
	require.Equal(t, llm.ReasoningEffort("medium"), opts.Efforts[1])
	require.Equal(t, llm.ReasoningEffort("high"), opts.Efforts[2])
	require.Equal(t, llm.ReasoningEffortOff, opts.Efforts[3])
	require.Equal(t, llm.ReasoningEffort("medium"), opts.Default)
}

func TestClient_ReasoningOptions_NoReasoning(t *testing.T) {
	url := modelsServer(t, http.StatusOK, modelsListResponse("sarvam-105b", 128000), nil)

	client := New("test-key", WithBaseURL(url))
	opts, err := client.ReasoningOptions(context.Background())

	require.NoError(t, err)
	require.Empty(t, opts.Efforts)
	require.Equal(t, llm.ReasoningEffort(""), opts.Default)
}

func TestClient_ReasoningOptions_NoDisable(t *testing.T) {
	url := modelsServer(t, http.StatusOK, modelsListResponseWithReasoning("sarvam-105b", 128000, []string{"low", "medium", "high"}, "medium", false), nil)

	client := New("test-key", WithBaseURL(url))
	opts, err := client.ReasoningOptions(context.Background())

	require.NoError(t, err)
	require.Len(t, opts.Efforts, 3)
	require.Equal(t, llm.ReasoningEffort("low"), opts.Efforts[0])
	require.Equal(t, llm.ReasoningEffort("medium"), opts.Efforts[1])
	require.Equal(t, llm.ReasoningEffort("high"), opts.Efforts[2])
	require.NotContains(t, opts.Efforts, llm.ReasoningEffortOff)
	require.Equal(t, llm.ReasoningEffort("medium"), opts.Default)
}

func TestClient_ReasoningOptions_ModelNotFound(t *testing.T) {
	url := modelsServer(t, http.StatusOK, modelsListResponseWithReasoning("other-model", 32000, []string{"low"}, "low", true), nil)

	client := New("test-key", WithBaseURL(url))
	_, err := client.ReasoningOptions(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "model not found")
}

func TestClient_ReasoningOptions_Non2xx(t *testing.T) {
	url := modelsServer(t, http.StatusUnauthorized, map[string]any{"error": "unauthorized"}, nil)

	client := New("test-key", WithBaseURL(url))
	_, err := client.ReasoningOptions(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 401")
}

func TestClient_ReasoningOptions_BadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-json"))
	}))
	t.Cleanup(srv.Close)

	client := New("test-key", WithBaseURL(srv.URL))
	_, err := client.ReasoningOptions(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode response")
}

func TestClient_NextMessage_SendsReasoningEffort(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello!"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "high", req.ReasoningEffort)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	req := llm.Request{
		Messages:        []llm.Message{llm.NewUserMessage("hello")},
		ReasoningEffort: llm.ReasoningEffort("high"),
	}
	_, _ = client.NextMessage(context.Background(), req)
}

func TestClient_NextMessage_OmitsReasoningEffortWhenEmpty(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello!"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "", req.ReasoningEffort)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	req := llm.Request{
		Messages:        []llm.Message{llm.NewUserMessage("hello")},
		ReasoningEffort: "",
	}
	_, _ = client.NextMessage(context.Background(), req)
}

func TestClient_NextMessage_WithResponseSchema_SendsResponseFormat(t *testing.T) {
	rawSchema := json.RawMessage(`{"type":"object","properties":{"items":{"type":"array"}},"required":["items"],"additionalProperties":false}`)
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse(`{"items":[]}`),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.NotNil(t, req.ResponseFormat)
			assert.Equal(t, "json_schema", req.ResponseFormat.Type)
			require.NotNil(t, req.ResponseFormat.JSONSchema)
			assert.Equal(t, "compaction_result", req.ResponseFormat.JSONSchema.Name)
			assert.Equal(t, "Complete compacted context.", req.ResponseFormat.JSONSchema.Description)
			assert.True(t, req.ResponseFormat.JSONSchema.Strict)
			assert.JSONEq(t, string(rawSchema), string(req.ResponseFormat.JSONSchema.Schema))
		},
	}))

	client := New("test-key", WithBaseURL(url))
	req := userRequest("hello")
	req.ResponseSchema = &llm.ResponseSchema{
		Name:        "compaction_result",
		Description: "Complete compacted context.",
		Schema:      rawSchema,
		Strict:      true,
	}
	_, err := client.NextMessage(context.Background(), req)

	require.NoError(t, err)
}

func TestClient_NextMessage_OmitsResponseFormatWhenNoSchema(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello!"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			assert.Nil(t, req.ResponseFormat)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	_, _ = client.NextMessage(context.Background(), userRequest("hello"))
}

func TestClient_NextMessage_OmitsReasoningEffortWhenOff(t *testing.T) {
	url := testServer(t, defaultHandler(t, testHandlerConfig{
		response: plainTextResponse("Hello!"),
		requestChecker: func(r *http.Request, req *chatRequest) {
			require.Equal(t, "", req.ReasoningEffort)
		},
	}))

	client := New("test-key", WithBaseURL(url))
	req := llm.Request{
		Messages:        []llm.Message{llm.NewUserMessage("hello")},
		ReasoningEffort: llm.ReasoningEffortOff,
	}
	_, _ = client.NextMessage(context.Background(), req)
}
