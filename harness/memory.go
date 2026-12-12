package harness

import "ai_agent/harness/llm"

type Memory struct {
	messages []llm.Message
}

func (m *Memory) AllMessages() []llm.Message {
	if m.messages == nil {
		return nil
	}
	result := make([]llm.Message, len(m.messages))
	copy(result, m.messages)
	return result
}

func (m *Memory) AppendUserMessage(content string) {
	m.messages = append(m.messages, llm.NewUserMessage(content))
}

func (m *Memory) AppendAssistantMessage(content string, toolCalls ...llm.ToolCall) {
	m.messages = append(m.messages, llm.NewAssistantMessage(content, toolCalls...))
}

func (m *Memory) AppendToolMessage(content string, callID llm.CallID) {
	m.messages = append(m.messages, llm.NewToolMessage(content, callID))
}

func (m *Memory) Reset() {
	m.messages = nil
}

func (m *Memory) Pop() {
	if len(m.messages) > 0 {
		m.messages = m.messages[:len(m.messages)-1]
	}
}
