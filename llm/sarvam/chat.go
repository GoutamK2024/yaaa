package sarvam

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/GoutamK2024/yaaa/harness/llm"
)

type chatRequest struct {
	Model           string          `json:"model"`
	Messages        []chatMessage   `json:"messages"`
	Tools           []chatTool      `json:"tools,omitempty"`
	ToolChoice      string          `json:"tool_choice,omitempty"`
	MaxTokens       int             `json:"max_tokens,omitempty"`
	Temperature     float64         `json:"temperature,omitempty"`
	ReasoningEffort string          `json:"reasoning_effort,omitempty"`
	ResponseFormat  *responseFormat `json:"response_format,omitempty"`
}

type responseFormat struct {
	Type       string          `json:"type"`
	JSONSchema *jsonSchemaSpec `json:"json_schema,omitempty"`
}

type jsonSchemaSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Schema      json.RawMessage `json:"schema"`
	Strict      bool            `json:"strict,omitempty"`
}

type chatMessage struct {
	Role             string         `json:"role"`
	Content          string         `json:"content,omitempty"`
	ReasoningContent string         `json:"reasoning_content,omitempty"`
	ToolCalls        []chatToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string         `json:"tool_call_id,omitempty"`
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

type chatUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
	Usage   *chatUsage   `json:"usage,omitempty"`
	Error   *apiError    `json:"error,omitempty"`
}

type chatChoice struct {
	Index        int         `json:"index"`
	Message      chatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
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

	reasoningEffort := ""
	if req.ReasoningEffort != "" && req.ReasoningEffort != llm.ReasoningEffortOff {
		reasoningEffort = string(req.ReasoningEffort)
	}

	var responseFormatValue *responseFormat
	if req.ResponseSchema != nil {
		responseFormatValue = &responseFormat{
			Type: "json_schema",
			JSONSchema: &jsonSchemaSpec{
				Name:        req.ResponseSchema.Name,
				Description: req.ResponseSchema.Description,
				Schema:      append(json.RawMessage(nil), req.ResponseSchema.Schema...),
				Strict:      req.ResponseSchema.Strict,
			},
		}
	}

	requestBody := chatRequest{
		Model:           c.model,
		Messages:        messages,
		Tools:           tools,
		ToolChoice:      toolChoice,
		MaxTokens:       c.maxTokens,
		ReasoningEffort: reasoningEffort,
		ResponseFormat:  responseFormatValue,
	}

	var chatResp chatResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v2/chat/completions", requestBody, &chatResp); err != nil {
		return llm.Response{}, err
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

	usage := llm.Usage{}
	if chatResp.Usage != nil {
		usage = llm.Usage{
			PromptTokens:     chatResp.Usage.PromptTokens,
			CompletionTokens: chatResp.Usage.CompletionTokens,
			TotalTokens:      chatResp.Usage.TotalTokens,
		}
	}

	return llm.Response{
		Message:          content,
		ReasoningContent: choice.Message.ReasoningContent,
		FinishReason:     normalizeFinishReason(choice.FinishReason),
		RawFinishReason:  choice.FinishReason,
		ToolCalls:        toolCalls,
		Usage:            usage,
	}, nil
}

func normalizeFinishReason(reason string) llm.FinishReason {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "stop":
		return llm.FinishReasonStop
	case "length", "max_tokens":
		return llm.FinishReasonLength
	case "tool_calls", "function_call":
		return llm.FinishReasonToolCalls
	case "content_filter":
		return llm.FinishReasonContentFilter
	case "refusal":
		return llm.FinishReasonRefusal
	default:
		return llm.FinishReasonUnknown
	}
}
