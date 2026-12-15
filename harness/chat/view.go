package chat

import (
	"context"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const toastDuration = 2 * time.Second

type View struct {
	chat       *Chat
	viewport   viewport.Model
	inputStyle lipgloss.Style
	toast      string
	ready      bool
	atBottom   bool
	width      int
	height     int
	ctx        context.Context
	newProgram func(tea.Model) (tea.Model, error)
}

func NewView(chat *Chat) *View {
	return &View{
		chat:     chat,
		viewport: viewport.New(),
		inputStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1),
		atBottom: true,
		newProgram: func(m tea.Model) (tea.Model, error) {
			return tea.NewProgram(m).Run()
		},
	}
}

func (v *View) Chat() *Chat {
	return v.chat
}

func (v *View) Init() tea.Cmd {
	return nil
}

func (v *View) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if !v.ready {
			v.viewport = viewport.New()
			v.viewport.MouseWheelEnabled = true
			v.ready = true
		}
		v.width = msg.Width
		v.height = msg.Height
		v.syncLayout()
		return v, nil

	case tea.KeyPressMsg:
		key := msg.Key()

		switch key.Code {
		case tea.KeyUp:
			v.viewport.ScrollUp(1)
			v.checkAtBottom()
			return v, nil
		case tea.KeyDown:
			v.viewport.ScrollDown(1)
			v.checkAtBottom()
			return v, nil
		case tea.KeyPgUp:
			v.viewport.PageUp()
			v.checkAtBottom()
			return v, nil
		case tea.KeyPgDown:
			v.viewport.PageDown()
			v.checkAtBottom()
			return v, nil
		case tea.KeyHome:
			v.viewport.GotoTop()
			v.checkAtBottom()
			return v, nil
		case tea.KeyEnd:
			v.viewport.GotoBottom()
			v.atBottom = true
			return v, nil
		}

		if key.Code == tea.KeyEnter && key.Mod&tea.ModShift != 0 {
			v.chat.AppendInput("\n")
			v.syncLayout()
			return v, nil
		}

		if key.Code == tea.KeyEnter {
			input := strings.TrimSpace(v.chat.Input())
			if input != "" {
				v.chat.ClearInput()
				v.syncLayout()
				result, err := v.chat.ProcessInput(v.ctx, input)
				if err != nil {
					v.chat.SetError(err)
				}
				if result.ShouldQuit {
					return v, tea.Quit
				}
				v.atBottom = true
				v.syncLayout()
			}
			return v, nil
		}

		if key.Code == tea.KeyBackspace {
			v.chat.Backspace()
			v.syncLayout()
			return v, nil
		}

		if key.Mod&tea.ModCtrl != 0 && key.Code == 'c' {
			result, _ := v.chat.ProcessInput(v.ctx, "/quit")
			if result.ShouldQuit {
				return v, tea.Quit
			}
			return v, nil
		}

		if key.Text != "" {
			v.chat.AppendInput(key.Text)
			v.syncLayout()
			return v, nil
		}

		return v, nil

	case tea.MouseMsg:
		var cmd tea.Cmd
		v.viewport, cmd = v.viewport.Update(msg)
		v.checkAtBottom()
		return v, cmd
	}

	return v, nil
}

func (v *View) checkAtBottom() {
	v.atBottom = v.viewport.AtBottom()
}

func (v *View) renderInput() string {
	s := v.inputStyle
	if v.width > 0 {
		s = s.Width(v.width)
	}
	return s.Render("> " + v.chat.Input())
}

func (v *View) syncLayout() {
	if !v.ready || v.height == 0 {
		return
	}
	input := v.renderInput()
	v.viewport.SetWidth(v.width)
	v.viewport.SetHeight(max(1, v.height-lipgloss.Height(input)))
	v.updateViewport()
}

func (v *View) updateViewport() {
	var b strings.Builder
	for _, msg := range v.chat.Messages() {
		switch msg.Role {
		case "user":
			b.WriteString("You: ")
		case "assistant":
			b.WriteString("Assistant: ")
		case "tool-call":
			b.WriteString("Tool call: ")
		case "tool-result":
			b.WriteString("Tool result: ")
		default:
			b.WriteString("System: ")
		}
		b.WriteString(msg.Content)
		b.WriteString("\n\n")
	}
	v.viewport.SetContent(strings.TrimSuffix(b.String(), "\n\n"))
	if v.atBottom {
		v.viewport.GotoBottom()
	}
}

func (v *View) View() tea.View {
	if !v.ready {
		view := tea.NewView("Loading...")
		view.AltScreen = true
		return view
	}

	var b strings.Builder
	b.WriteString(v.viewport.View())
	b.WriteString("\n")
	b.WriteString(v.renderInput())

	view := tea.NewView(b.String())
	view.MouseMode = tea.MouseModeCellMotion
	view.AltScreen = true
	return view
}

func (v *View) Run(ctx context.Context) error {
	v.ctx = ctx
	fn := v.newProgram
	if fn == nil {
		fn = func(m tea.Model) (tea.Model, error) { return tea.NewProgram(m).Run() }
	}
	_, err := fn(v)
	return err
}
