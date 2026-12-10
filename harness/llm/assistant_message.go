package llm

type AssistantMessage struct {
	content   string
	toolCalls []ToolCall
}

func (m *AssistantMessage) Role() string    { return "assistant" }
func (m *AssistantMessage) Content() string { return m.content }
func (m *AssistantMessage) ToolCalls() []ToolCall {
	return m.toolCalls
}

func NewAssistantMessage(content string, toolCalls ...ToolCall) *AssistantMessage {
	return &AssistantMessage{content: content, toolCalls: toolCalls}
}
