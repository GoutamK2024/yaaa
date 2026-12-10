package llm

type SystemMessage struct {
	content string
}

func (m *SystemMessage) Role() string    { return "system" }
func (m *SystemMessage) Content() string { return m.content }

func NewSystemMessage(content string) *SystemMessage {
	return &SystemMessage{content: content}
}
