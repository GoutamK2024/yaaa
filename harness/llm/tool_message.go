package llm

type ToolMessage struct {
	content string
	callID  CallID
}

func (m *ToolMessage) Role() string    { return "tool" }
func (m *ToolMessage) Content() string { return m.content }
func (m *ToolMessage) CallID() CallID  { return m.callID }

func NewToolMessage(content string, callID CallID) *ToolMessage {
	return &ToolMessage{content: content, callID: callID}
}
