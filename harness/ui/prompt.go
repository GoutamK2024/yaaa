package ui

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const promptTextHeight = 3

type promptInput struct {
	textarea textarea.Model
	style    lipgloss.Style
	width    int
	height   int
}

func newPromptInput() promptInput {
	t := textarea.New()
	t.Placeholder = "Type your message..."
	t.Focus()
	t.SetHeight(promptTextHeight)
	t.ShowLineNumbers = false
	styles := t.Styles()
	styles.Focused.CursorLine = lipgloss.NewStyle()
	styles.Blurred.CursorLine = lipgloss.NewStyle()
	styles.Focused.EndOfBuffer = lipgloss.NewStyle()
	styles.Blurred.EndOfBuffer = lipgloss.NewStyle()
	styles.Focused.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	styles.Blurred.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	t.SetStyles(styles)
	return promptInput{
		textarea: t,
		style: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1),
	}
}

func (p *promptInput) Resize(width, height int) {
	p.width = width
	p.height = height
	innerWidth := width - p.style.GetHorizontalFrameSize()
	if innerWidth < 1 {
		innerWidth = 1
	}
	innerHeight := height - p.style.GetVerticalFrameSize()
	textHeight := innerHeight - 1
	if textHeight < 1 {
		textHeight = 1
	}
	p.textarea.SetWidth(innerWidth)
	p.textarea.SetHeight(textHeight)
}

func (p *promptInput) Update(msg tea.Msg) (submitted bool, text string, cmd tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
		key := keyMsg.Key()
		if key.Code == tea.KeyEnter && key.Mod&tea.ModShift != 0 {
			p.textarea.SetValue(p.textarea.Value() + "\n")
			return false, "", nil
		}
		if key.Code == tea.KeyEnter && key.Mod&tea.ModShift == 0 {
			value := strings.TrimSpace(p.textarea.Value())
			if value == "" {
				return false, "", nil
			}
			p.textarea.Reset()
			return true, value, nil
		}
	}
	p.textarea, cmd = p.textarea.Update(msg)
	return false, "", cmd
}

func (p *promptInput) Value() string {
	return p.textarea.Value()
}

func (p *promptInput) Clear() {
	p.textarea.Reset()
}

func (p *promptInput) Render(busy bool) string {
	if p.width <= 0 || p.height <= 0 {
		return ""
	}
	status := ""
	if busy {
		status = lipgloss.NewStyle().Faint(true).Render("Assistant is thinking…")
	}
	content := p.textarea.View() + "\n" + status
	return p.style.Width(p.width).Height(p.height).Render(content)
}
