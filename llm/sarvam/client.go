package sarvam

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"ai_agent/harness/llm"
)

const (
	defaultBaseURL = "https://api.sarvam.ai"
	defaultModel   = "sarvam-105b"
	defaultTimeout = 60 * time.Second
)

type Client struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

type Option func(*Client)

func WithModel(model string) Option {
	return func(c *Client) {
		c.model = model
	}
}

func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		c.httpClient = client
	}
}

func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		model:      defaultModel,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Tools       []chatTool    `json:"tools,omitempty"`
	ToolChoice  string        `json:"tool_choice,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
}

type chatMessage struct {
	Role       string         `json:"role"`
	Content    string         `json:"content,omitempty"`
	ToolCalls  []chatToolCall `json:"tool_calls,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
}

type chatToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function chatFunctionCall `json:"function"`
}

type chatFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type chatFunctionDef struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
}

type chatTool struct {
	Type     string          `json:"type"`
	Function chatFunctionDef `json:"function"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
	Error   *apiError    `json:"error,omitempty"`
}

type chatChoice struct {
	Index        int         `json:"index"`
	Message      chatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type apiError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

func (c *Client) NextMessage(ctx context.Context, req llm.Request) (llm.Response, error) {
	messages := make([]chatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		switch msg := m.(type) {
		case *llm.UserMessage:
			messages = append(messages, chatMessage{Role: "user", Content: msg.Content()})
		case *llm.SystemMessage:
			messages = append(messages, chatMessage{Role: "system", Content: msg.Content()})
		case *llm.AssistantMessage:
			toolCalls := make([]chatToolCall, 0, len(msg.ToolCalls()))
			for _, tc := range msg.ToolCalls() {
				toolCalls = append(toolCalls, chatToolCall{
					ID:   string(tc.CallID),
					Type: "function",
					Function: chatFunctionCall{
						Name:      tc.Name,
						Arguments: string(tc.Arguments),
					},
				})
			}
			messages = append(messages, chatMessage{
				Role:      "assistant",
				Content:   msg.Content(),
				ToolCalls: toolCalls,
			})
		case *llm.ToolMessage:
			messages = append(messages, chatMessage{
				Role:       "tool",
				Content:    msg.Content(),
				ToolCallID: string(msg.CallID()),
			})
		default:
			return llm.Response{}, fmt.Errorf("unknown message type: %T", m)
		}
	}

	var tools []chatTool
	var toolChoice string
	if len(req.Tools) > 0 {
		tools = make([]chatTool, 0, len(req.Tools))
		for _, t := range req.Tools {
			var inputSchema map[string]any
			if len(t.InputSchema) > 0 {
				_ = json.Unmarshal(t.InputSchema, &inputSchema)
			}
			tools = append(tools, chatTool{
				Type: "function",
				Function: chatFunctionDef{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  inputSchema,
				},
			})
		}
		toolChoice = "auto"
	}

	requestBody := chatRequest{
		Model:      c.model,
		Messages:   messages,
		Tools:      tools,
		ToolChoice: toolChoice,
		MaxTokens:  4096,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return llm.Response{}, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v2/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return llm.Response{}, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api-subscription-key", c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return llm.Response{}, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return llm.Response{}, fmt.Errorf("read response: %w", err)
	}

	var chatResp chatResponse
	if err := json.Unmarshal(bodyBytes, &chatResp); err != nil {
		if resp.StatusCode != http.StatusOK {
			return llm.Response{}, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(bodyBytes))
		}
		return llm.Response{}, fmt.Errorf("decode response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		if chatResp.Error != nil {
			return llm.Response{}, fmt.Errorf("API error (%s): %s", chatResp.Error.Code, chatResp.Error.Message)
		}
		return llm.Response{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	if len(chatResp.Choices) == 0 {
		return llm.Response{}, fmt.Errorf("no choices in response")
	}

	choice := chatResp.Choices[0]
	content := choice.Message.Content
	if content == "" {
		content = ""
	}

	toolCalls := make([]llm.ToolCall, 0, len(choice.Message.ToolCalls))
	for _, tc := range choice.Message.ToolCalls {
		toolCalls = append(toolCalls, llm.ToolCall{
			Name:      tc.Function.Name,
			CallID:    llm.CallID(tc.ID),
			Arguments: json.RawMessage(tc.Function.Arguments),
		})
	}

	return llm.Response{
		Message:   content,
		ToolCalls: toolCalls,
	}, nil
}
