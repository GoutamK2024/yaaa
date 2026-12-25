package ui

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/GoutamK2024/yaaa/harness/chat"
)

type transcript struct {
	viewport viewport.Model
	style    lipgloss.Style
	width    int
	height   int
	messages []chat.Message
}

func newTranscript() transcript {
	v := viewport.New()
	v.MouseWheelEnabled = true
	v.SoftWrap = true
	return transcript{
		viewport: v,
		style: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1),
	}
}

func (t *transcript) Resize(width, height int) {
	t.width = width
	t.height = height
	innerWidth := width - t.style.GetHorizontalFrameSize()
	if innerWidth < 1 {
		innerWidth = 1
	}
	innerHeight := height - t.style.GetVerticalFrameSize()
	if innerHeight < 1 {
		innerHeight = 1
	}
	t.viewport.SetWidth(innerWidth)
	t.viewport.SetHeight(innerHeight)
}

func (t *transcript) AddMessage(msg chat.Message) {
	t.messages = append(t.messages, msg)
	t.render()
	t.viewport.GotoBottom()
}

func (t *transcript) render() {
	var b strings.Builder
	for i, msg := range t.messages {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(roleLabel(msg.Role))
		b.WriteString(msg.Content)
	}
	t.viewport.SetContent(b.String())
}

func roleLabel(role string) string {
	switch role {
	case "user":
		return "You: "
	case "assistant":
		return "Assistant: "
	case "tool-call":
		return "Tool call: "
	case "tool-result":
		return "Tool result: "
	default:
		return "System: "
	}
}

func (t *transcript) PageUp() {
	t.viewport.PageUp()
}

func (t *transcript) PageDown() {
	t.viewport.PageDown()
}

func (t *transcript) GotoTop() {
	t.viewport.GotoTop()
}

func (t *transcript) GotoBottom() {
	t.viewport.GotoBottom()
}

func (t *transcript) HandleMouse(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	t.viewport, cmd = t.viewport.Update(msg)
	return cmd
}

func (t *transcript) Render() string {
	if t.width <= 0 || t.height <= 0 {
		return ""
	}
	return t.style.Width(t.width).Height(t.height).Render(t.viewport.View())
}
