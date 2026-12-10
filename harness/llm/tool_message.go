package llm

type ToolMessage struct {
	content string
	callID  string
}

func (m ToolMessage) Role() string    { return "tool" }
func (m ToolMessage) Content() string { return m.content }
func (m ToolMessage) CallID() string  { return m.callID }

func NewToolMessage(content, callID string) ToolMessage {
	return ToolMessage{content: content, callID: callID}
}
