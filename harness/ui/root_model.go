package ui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/GoutamK2024/yaaa/harness/chat"
)

const promptHeight = 6 // 3 textarea lines + 1 status line + 2 border

type SubmitFunc func(ctx context.Context, text string) (chat.ControlResult, error)

type eventMsg struct {
	ev event
}

type eventsClosedMsg struct{}

type RootModel struct {
	queue  *EventQueue
	submit SubmitFunc

	transcript transcript
	prompt     promptInput
	modal      selectionDialog

	width    int
	height   int
	busy     bool
	quitting bool

	baseCtx       context.Context
	turnCancel    context.CancelFunc
	pendingSelect *selectionRequest
}

func NewRootModel(queue *EventQueue, submit SubmitFunc) *RootModel {
	return &RootModel{
		queue:      queue,
		submit:     submit,
		transcript: newTranscript(),
		prompt:     newPromptInput(),
		modal:      newSelectionDialog(),
	}
}

func (r *RootModel) Init() tea.Cmd {
	return r.waitForEvent()
}

func (r *RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		r.width = msg.Width
		r.height = msg.Height
		r.layout()
		return r, nil

	case tea.KeyPressMsg:
		if r.modal.Active() {
			r.handleModalKey(msg)
			return r, nil
		}
		return r, r.handleNormalKey(msg)

	case tea.MouseMsg:
		if r.modal.Active() {
			return r, nil
		}
		return r, r.transcript.HandleMouse(msg)

	case eventMsg:
		cmd := r.handleEvent(msg.ev)
		if r.quitting {
			return r, cmd
		}
		return r, tea.Batch(cmd, r.waitForEvent())

	case eventsClosedMsg:
		return r, nil
	}

	return r, nil
}

func (r *RootModel) View() tea.View {
	if r.modal.Active() {
		view := tea.NewView(r.modal.Render(r.width, r.height))
		view.AltScreen = true
		view.MouseMode = tea.MouseModeNone
		return view
	}
	content := lipgloss.JoinVertical(lipgloss.Left, r.transcript.Render(), r.prompt.Render(r.busy))
	view := tea.NewView(content)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

func (r *RootModel) Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	r.baseCtx = ctx
	p := tea.NewProgram(r, tea.WithContext(ctx))
	_, err := p.Run()
	r.cancelTurn()
	r.queue.Close()
	return err
}

func (r *RootModel) Select(ctx context.Context, title string, options []string, current int) (string, bool, error) {
	return r.queue.requestSelection(ctx, title, options, current)
}

func (r *RootModel) waitForEvent() tea.Cmd {
	queue := r.queue
	return func() tea.Msg {
		select {
		case ev := <-queue.events:
			return eventMsg{ev: ev}
		case <-queue.done:
			return eventsClosedMsg{}
		}
	}
}

func (r *RootModel) handleEvent(ev event) tea.Cmd {
	switch {
	case ev.message != nil:
		r.transcript.AddMessage(*ev.message)
		return nil

	case ev.turn != nil:
		r.busy = false
		if r.turnCancel != nil {
			r.turnCancel()
			r.turnCancel = nil
		}
		if ev.turn.err != nil {
			r.transcript.AddMessage(chat.Message{
				Role:    "system",
				Content: "Error: " + ev.turn.err.Error(),
			})
		}
		if ev.turn.result.ShouldQuit {
			r.quitting = true
			return tea.Quit
		}
		return nil

	case ev.selectReq != nil:
		r.openSelection(ev.selectReq)
		return nil
	}
	return nil
}

func (r *RootModel) openSelection(req *selectionRequest) {
	r.pendingSelect = req
	if !r.modal.Open(req.title, req.options, req.current) {
		r.replySelection(selectionReply{ok: false})
		r.pendingSelect = nil
		return
	}
}

func (r *RootModel) replySelection(rep selectionReply) {
	if r.pendingSelect == nil {
		return
	}
	select {
	case r.pendingSelect.reply <- rep:
	default:
	}
	r.pendingSelect = nil
}

func (r *RootModel) handleModalKey(msg tea.KeyPressMsg) {
	key := msg.Key()
	switch key.Code {
	case tea.KeyUp:
		r.modal.Move(-1)
	case tea.KeyDown:
		r.modal.Move(1)
	case tea.KeyEnter:
		choice, ok := r.modal.Confirm()
		r.replySelection(selectionReply{choice: choice, ok: ok})
	case tea.KeyEscape:
		r.modal.Cancel()
		r.replySelection(selectionReply{ok: false})
	default:
		if key.Mod&tea.ModCtrl != 0 && key.Code == 'c' {
			r.modal.Cancel()
			r.replySelection(selectionReply{ok: false})
		}
	}
}

func (r *RootModel) handleNormalKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.Key()
	if key.Mod&tea.ModCtrl != 0 && key.Code == 'c' {
		r.cancelTurn()
		r.quitting = true
		return tea.Quit
	}
	switch key.Code {
	case tea.KeyPgUp, tea.KeyKpPgUp:
		r.transcript.PageUp()
		return nil
	case tea.KeyPgDown, tea.KeyKpPgDown:
		r.transcript.PageDown()
		return nil
	case tea.KeyHome:
		r.transcript.GotoTop()
		return nil
	case tea.KeyEnd:
		r.transcript.GotoBottom()
		return nil
	}
	if key.Code == tea.KeyEnter && key.Mod&tea.ModShift == 0 && r.busy {
		return nil
	}
	submitted, text, cmd := r.prompt.Update(msg)
	if !submitted {
		return cmd
	}
	return r.startTurn(text)
}

func (r *RootModel) startTurn(text string) tea.Cmd {
	base := r.baseCtx
	if base == nil {
		base = context.Background()
	}
	turnCtx, cancel := context.WithCancel(base)
	r.turnCancel = cancel
	r.busy = true
	submit := r.submit
	queue := r.queue
	return func() tea.Msg {
		var result chat.ControlResult
		var err error
		if submit != nil {
			result, err = submit(turnCtx, text)
		}
		queue.pushTurnDone(result, err)
		return nil
	}
}

func (r *RootModel) cancelTurn() {
	if r.turnCancel != nil {
		r.turnCancel()
		r.turnCancel = nil
	}
	r.busy = false
}

func (r *RootModel) layout() {
	if r.width <= 0 || r.height <= 0 {
		return
	}
	messagesHeight := r.height - promptHeight - 1
	if messagesHeight < 1 {
		messagesHeight = 1
	}
	r.transcript.Resize(r.width, messagesHeight)
	r.prompt.Resize(r.width, promptHeight)
}
