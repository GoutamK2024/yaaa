package harness

import "github.com/GoutamK2024/yaaa/harness/llm"

type Conversations struct {
	messages []llm.Message
}

func (m *Conversations) AllMessages() []llm.Message {
	if m.messages == nil {
		return nil
	}
	result := make([]llm.Message, len(m.messages))
	copy(result, m.messages)
	return result
}

func (m *Conversations) AppendUserMessage(content string) {
	m.messages = append(m.messages, llm.NewUserMessage(content))
}

func (m *Conversations) AppendAssistantMessage(content string, toolCalls ...llm.ToolCall) {
	m.messages = append(m.messages, llm.NewAssistantMessage(content, toolCalls...))
}

func (m *Conversations) AppendToolMessage(content string, callID llm.CallID) {
	m.messages = append(m.messages, llm.NewToolMessage(content, callID))
}

func (m *Conversations) Reset() {
	m.messages = nil
}

func (m *Conversations) Pop() {
	if len(m.messages) > 0 {
		m.messages = m.messages[:len(m.messages)-1]
	}
}
