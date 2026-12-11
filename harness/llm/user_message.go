package llm

type UserMessage struct {
	content string
}

func (m *UserMessage) Content() string { return m.content }

func NewUserMessage(content string) *UserMessage {
	return &UserMessage{content: content}
}
