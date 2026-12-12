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

type programRunner interface {
	Run() (tea.Model, error)
}

type View struct {
	chat       *Chat
	viewport   viewport.Model
	inputStyle lipgloss.Style
	toast      string
	ready      bool
	atBottom   bool
	ctx        context.Context
	newProgram func(tea.Model) programRunner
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
		newProgram: func(m tea.Model) programRunner {
			return tea.NewProgram(m)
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
	var cmds []tea.Cmd

	if _, ok := msg.(tea.MouseMsg); ok {
		var cmd tea.Cmd
		v.viewport, cmd = v.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if !v.ready {
			v.viewport = viewport.New()
			v.viewport.MouseWheelEnabled = true
			v.ready = true
		}
		v.viewport.SetWidth(msg.Width)
		v.viewport.SetHeight(msg.Height - 3)
		v.updateViewport()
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
			return v, nil
		}

		if key.Code == tea.KeyEnter {
			input := strings.TrimSpace(v.chat.Input())
			if input != "" {
				v.chat.ClearInput()
				result, err := v.chat.ProcessInput(v.ctx, input)
				if err != nil {
					v.chat.SetError(err)
				}
				if result.ShouldQuit {
					return v, tea.Quit
				}
				// Force viewport update after message is added
				v.updateViewport()
				v.viewport.GotoBottom()
				v.atBottom = true
			}
			return v, nil
		}

		if key.Code == tea.KeyBackspace {
			v.chat.Backspace()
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
			return v, nil
		}

		return v, nil

	case tea.MouseMsg:
		m := msg.Mouse()
		switch m.Button {
		case tea.MouseWheelUp:
			v.viewport.ScrollUp(3)
			v.checkAtBottom()
			return v, nil
		case tea.MouseWheelDown:
			v.viewport.ScrollDown(3)
			v.checkAtBottom()
			return v, nil
		}
	}

	return v, tea.Batch(cmds...)
}

func (v *View) checkAtBottom() {
	v.atBottom = v.viewport.AtBottom()
}

func (v *View) updateViewport() {
	var b strings.Builder
	for _, msg := range v.chat.Messages() {
		switch msg.Role {
		case "user":
			b.WriteString("You: ")
		case "assistant":
			b.WriteString("Assistant: ")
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
		return tea.NewView("Loading...")
	}

	var b strings.Builder
	b.WriteString(v.viewport.View())

	b.WriteString("\n")

	inputStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("8")).
		Padding(0, 1).
		Width(v.viewport.Width())

	inputContent := "> " + v.chat.Input()
	b.WriteString(inputStyle.Render(inputContent))

	return tea.NewView(b.String())
}

func (v *View) Run(ctx context.Context) error {
	v.ctx = ctx
	fn := v.newProgram
	if fn == nil {
		fn = func(m tea.Model) programRunner { return tea.NewProgram(m) }
	}
	p := fn(v)
	_, err := p.Run()
	return err
}
