package ui

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
	"github.com/GoutamK2024/yaaa/harness/chat"
)

var errTest = errors.New("test error")

func newTestRoot(submit SubmitFunc) (*RootModel, *EventQueue) {
	queue := NewEventQueue(32)
	root := NewRootModel(queue, submit)
	return root, queue
}

func updateRoot(root *RootModel, msg tea.Msg) tea.Cmd {
	_, cmd := root.Update(msg)
	return cmd
}

func resizeRoot(root *RootModel, width, height int) {
	updateRoot(root, tea.WindowSizeMsg{Width: width, Height: height})
}

func keyMsg(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code})
}

func charMsg(text string) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: rune(text[0]), Text: text})
}

func submitPrompt(root *RootModel, text string) tea.Cmd {
	root.prompt.textarea.SetValue(text)
	return updateRoot(root, keyMsg(tea.KeyEnter))
}

func nextEvent(t *testing.T, root *RootModel) event {
	t.Helper()
	select {
	case ev := <-root.queue.events:
		return ev
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
		return event{}
	}
}

func drainEvents(t *testing.T, root *RootModel, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		ev := nextEvent(t, root)
		updateRoot(root, eventMsg{ev: ev})
	}
}

func addNumberedMessages(root *RootModel, count int) {
	for i := 0; i < count; i++ {
		root.transcript.AddMessage(chat.Message{Role: "user", Content: fmt.Sprintf("message-%02d", i)})
	}
}

func TestTranscript_RenderRoles(t *testing.T) {
	tr := newTranscript()
	tr.Resize(80, 24)
	tr.AddMessage(chat.Message{Role: "user", Content: "hello"})
	tr.AddMessage(chat.Message{Role: "assistant", Content: "hi there"})
	tr.AddMessage(chat.Message{Role: "tool-call", Content: "tool result"})
	tr.AddMessage(chat.Message{Role: "tool-result", Content: "result"})
	tr.AddMessage(chat.Message{Role: "system", Content: "notice"})

	view := tr.Render()
	require.Contains(t, view, "You: hello")
	require.Contains(t, view, "Assistant: hi there")
	require.Contains(t, view, "Tool call: tool result")
	require.Contains(t, view, "Tool result: result")
	require.Contains(t, view, "System: notice")
}

func TestTranscript_EmptySize(t *testing.T) {
	tr := newTranscript()
	require.Equal(t, "", tr.Render())
}

func TestEventQueue_FIFOAndClose(t *testing.T) {
	q := NewEventQueue(4)
	q.Emit(chat.Message{Role: "user", Content: "one"})
	q.pushTurnDone(chat.ControlResult{ShouldQuit: true}, nil)

	ev1 := <-q.events
	require.NotNil(t, ev1.message)
	require.Equal(t, "one", ev1.message.Content)

	ev2 := <-q.events
	require.NotNil(t, ev2.turn)
	require.True(t, ev2.turn.result.ShouldQuit)

	q.Close()
	_, ok, err := q.requestSelection(context.Background(), "title", []string{"a"}, 0)
	require.False(t, ok)
	require.Error(t, err)
}

func TestEventQueue_RequestSelection(t *testing.T) {
	q := NewEventQueue(4)
	resultCh := make(chan struct {
		choice string
		ok     bool
		err    error
	}, 1)
	go func() {
		choice, ok, err := q.requestSelection(context.Background(), "Pick", []string{"a", "b"}, 1)
		resultCh <- struct {
			choice string
			ok     bool
			err    error
		}{choice, ok, err}
	}()

	ev := <-q.events
	require.NotNil(t, ev.selectReq)
	require.Equal(t, "Pick", ev.selectReq.title)
	require.Equal(t, []string{"a", "b"}, ev.selectReq.options)
	ev.selectReq.reply <- selectionReply{choice: "b", ok: true}

	res := <-resultCh
	require.NoError(t, res.err)
	require.True(t, res.ok)
	require.Equal(t, "b", res.choice)
}

func TestEventQueue_RequestSelectionContextCanceled(t *testing.T) {
	q := NewEventQueue(4)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, ok, err := q.requestSelection(ctx, "Pick", []string{"a"}, 0)
	require.False(t, ok)
	require.ErrorIs(t, err, context.Canceled)
}

func TestEventQueue_NewEventQueueCapacityZero(t *testing.T) {
	q := NewEventQueue(0)
	require.NotNil(t, q)
	require.Equal(t, 1, cap(q.events))
}

func TestEventQueue_RequestSelectionQueueClosed(t *testing.T) {
	q := NewEventQueue(2)
	q.Close()

	_, ok, err := q.requestSelection(context.Background(), "Pick", []string{"a"}, 0)
	require.False(t, ok)
	require.ErrorIs(t, err, context.Canceled)
}

func TestSelectionDialog_OpenEmptyOptions(t *testing.T) {
	d := newSelectionDialog()
	require.False(t, d.Open("Test", nil, 0))
	require.False(t, d.Active())
}

func TestSelectionDialog_OpenInvalidIndexClamps(t *testing.T) {
	d := newSelectionDialog()
	require.True(t, d.Open("Test", []string{"a", "b"}, 5))
	require.Equal(t, 0, d.index)
}

func TestSelectionDialog_MoveClamps(t *testing.T) {
	d := newSelectionDialog()
	d.Open("Test", []string{"a", "b", "c"}, 0)
	d.Move(-1)
	require.Equal(t, 0, d.index)
	d.Move(1)
	require.Equal(t, 1, d.index)
	d.Move(5)
	require.Equal(t, 2, d.index)
}

func TestSelectionDialog_ConfirmAndCancel(t *testing.T) {
	d := newSelectionDialog()
	d.Open("Test", []string{"a", "b"}, 1)
	choice, ok := d.Confirm()
	require.True(t, ok)
	require.Equal(t, "b", choice)
	require.False(t, d.Active())

	d.Open("Test", []string{"a", "b"}, 0)
	d.Cancel()
	require.False(t, d.Active())
	require.Empty(t, d.options)
}

func TestSelectionDialog_Render(t *testing.T) {
	d := newSelectionDialog()
	d.Open("Pick one", []string{"a", "b", "c"}, 0)

	content := d.Render(80, 24)
	require.Contains(t, content, "Pick one")
	require.Contains(t, content, "a")
	require.Contains(t, content, "b")
	require.Contains(t, content, "c")
}

func TestPromptInput_SubmitTrimsAndClears(t *testing.T) {
	p := newPromptInput()
	p.Resize(80, promptHeight)
	p.textarea.SetValue("  hello  ")

	submitted, text, _ := p.Update(keyMsg(tea.KeyEnter))
	require.True(t, submitted)
	require.Equal(t, "hello", text)
	require.Empty(t, p.Value())
}

func TestPromptInput_SubmitEmptyIgnored(t *testing.T) {
	p := newPromptInput()
	p.Resize(80, promptHeight)
	p.textarea.SetValue("   ")

	submitted, _, _ := p.Update(keyMsg(tea.KeyEnter))
	require.False(t, submitted)
}

func TestPromptInput_ShiftEnterAddsNewline(t *testing.T) {
	p := newPromptInput()
	p.Resize(80, promptHeight)
	p.textarea.SetValue("hello")

	submitted, _, _ := p.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter, Mod: tea.ModShift}))
	require.False(t, submitted)
	require.Equal(t, "hello\n", p.Value())
}

func TestPromptInput_TextInput(t *testing.T) {
	p := newPromptInput()
	p.Resize(80, promptHeight)

	p.Update(charMsg("x"))
	require.Equal(t, "x", p.Value())
}

func TestRootModel_InitReturnsEventCommand(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	require.NotNil(t, root.Init())
}

func TestRootModel_ViewComposition(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)
	root.transcript.AddMessage(chat.Message{Role: "user", Content: "hello"})
	root.prompt.textarea.SetValue("draft")

	view := root.View()
	require.Contains(t, view.Content, "hello")
	require.Contains(t, view.Content, "draft")
	require.True(t, view.AltScreen)
}

func TestRootModel_SubmitStartsTurnAndStreamsProgressively(t *testing.T) {
	queue := NewEventQueue(32)
	defer queue.Close()
	c := chat.New(queue.Emit)
	c.RegisterData(func(ctx context.Context, c *chat.Chat, msg string) error {
		c.AddMessage("assistant", "thinking")
		c.AddMessage("tool-call", "list {}")
		c.AddMessage("tool-result", "list: ok")
		c.AddMessage("assistant", "done")
		return nil
	})
	root := NewRootModel(queue, c.ProcessInput)
	resizeRoot(root, 80, 24)

	cmd := submitPrompt(root, "hello")
	require.NotNil(t, cmd)
	require.True(t, root.busy)
	require.Empty(t, root.prompt.Value())

	// Execute the async turn command (runs submit and queues message + turn events).
	cmd()

	// Events drain in FIFO order: user message first, still busy until turn done.
	updateRoot(root, eventMsg{ev: nextEvent(t, root)})
	require.True(t, root.busy)
	require.Contains(t, root.View().Content, "You: hello")

	updateRoot(root, eventMsg{ev: nextEvent(t, root)})
	require.True(t, root.busy)
	require.Contains(t, root.View().Content, "Assistant: thinking")

	updateRoot(root, eventMsg{ev: nextEvent(t, root)})
	require.Contains(t, root.View().Content, "Tool call:")
	updateRoot(root, eventMsg{ev: nextEvent(t, root)})
	require.Contains(t, root.View().Content, "Tool result:")
	updateRoot(root, eventMsg{ev: nextEvent(t, root)})
	require.Contains(t, root.View().Content, "Assistant: done")

	updateRoot(root, eventMsg{ev: nextEvent(t, root)})
	require.False(t, root.busy)
}

func TestRootModel_SubmitErrorShowsSystemMessage(t *testing.T) {
	root, queue := newTestRoot(func(ctx context.Context, text string) (chat.ControlResult, error) {
		return chat.ControlResult{}, errTest
	})
	defer queue.Close()
	resizeRoot(root, 80, 24)

	cmd := submitPrompt(root, "hello")
	require.NotNil(t, cmd)
	cmd()
	drainEvents(t, root, 1)

	require.False(t, root.busy)
	require.Contains(t, root.View().Content, "Error: test error")
}

func TestRootModel_TurnDoneShouldQuit(t *testing.T) {
	root, queue := newTestRoot(func(ctx context.Context, text string) (chat.ControlResult, error) {
		return chat.ControlResult{ShouldQuit: true}, nil
	})
	defer queue.Close()
	resizeRoot(root, 80, 24)

	cmd := submitPrompt(root, "/quit")
	require.NotNil(t, cmd)
	cmd()

	ev := nextEvent(t, root)
	quitCmd := updateRoot(root, eventMsg{ev: ev})
	require.NotNil(t, quitCmd)
	require.IsType(t, tea.QuitMsg{}, quitCmd())
}

func TestRootModel_EnterIgnoredWhileBusy(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	root, queue := newTestRoot(func(ctx context.Context, text string) (chat.ControlResult, error) {
		close(started)
		<-release
		return chat.ControlResult{}, nil
	})
	defer queue.Close()
	resizeRoot(root, 80, 24)

	cmd := submitPrompt(root, "first")
	require.NotNil(t, cmd)
	done := make(chan struct{})
	go func() {
		cmd()
		close(done)
	}()
	<-started

	root.prompt.textarea.SetValue("second")
	require.Nil(t, updateRoot(root, keyMsg(tea.KeyEnter)))
	require.Equal(t, "second", root.prompt.Value())
	require.True(t, root.busy)

	close(release)
	<-done
	drainEvents(t, root, 1)
	require.False(t, root.busy)
}

func TestRootModel_ScrollKeysAlwaysAllowedInNormalMode(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 60, 14)
	addNumberedMessages(root, 20)

	initialOffset := root.transcript.viewport.YOffset()
	initialView := root.View().Content
	require.Greater(t, initialOffset, 0)
	require.Contains(t, initialView, "message-19")

	updateRoot(root, keyMsg(tea.KeyPgUp))
	afterUpOffset := root.transcript.viewport.YOffset()
	afterUpView := root.View().Content
	require.Less(t, afterUpOffset, initialOffset)
	require.NotEqual(t, initialView, afterUpView)
	require.NotContains(t, afterUpView, "message-19")
	require.Contains(t, afterUpView, "message-16")

	updateRoot(root, keyMsg(tea.KeyPgDown))
	require.Greater(t, root.transcript.viewport.YOffset(), afterUpOffset)
	require.Contains(t, root.View().Content, "message-19")
}

func TestRootModel_KeypadPageKeysScrollDrawing(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 60, 14)
	addNumberedMessages(root, 20)

	initialView := root.View().Content
	require.Contains(t, initialView, "message-19")

	updateRoot(root, keyMsg(tea.KeyKpPgUp))
	afterUpView := root.View().Content
	require.NotEqual(t, initialView, afterUpView)
	require.NotContains(t, afterUpView, "message-19")
	require.Contains(t, afterUpView, "message-16")

	updateRoot(root, keyMsg(tea.KeyKpPgDown))
	require.Contains(t, root.View().Content, "message-19")
}

func TestRootModel_MouseWheelScrollsDrawing(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 60, 14)
	addNumberedMessages(root, 20)

	initialOffset := root.transcript.viewport.YOffset()
	initialView := root.View().Content
	require.Greater(t, initialOffset, 0)
	require.Contains(t, initialView, "message-19")

	for i := 0; i < 20; i++ {
		updateRoot(root, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	}
	require.Equal(t, 0, root.transcript.viewport.YOffset())
	upView := root.View().Content
	require.NotEqual(t, initialView, upView)
	require.Contains(t, upView, "message-00")
	require.NotContains(t, upView, "message-19")

	for i := 0; i < 20; i++ {
		updateRoot(root, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	}
	require.Equal(t, initialOffset, root.transcript.viewport.YOffset())
	require.Equal(t, initialView, root.View().Content)
}

func TestRootModel_ViewMouseModes(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)
	require.Equal(t, tea.MouseModeCellMotion, root.View().MouseMode)

	req := &selectionRequest{
		title:   "Pick",
		options: []string{"a", "b"},
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})
	require.Equal(t, tea.MouseModeNone, root.View().MouseMode)

	updateRoot(root, keyMsg(tea.KeyEscape))
	require.Equal(t, tea.MouseModeCellMotion, root.View().MouseMode)
}

func TestRootModel_ScrollAllowedWhileBusy(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	root, queue := newTestRoot(func(ctx context.Context, text string) (chat.ControlResult, error) {
		close(started)
		<-release
		return chat.ControlResult{}, nil
	})
	defer queue.Close()
	resizeRoot(root, 60, 14)
	addNumberedMessages(root, 20)

	cmd := submitPrompt(root, "hello")
	go func() {
		cmd()
	}()
	<-started

	before := root.transcript.viewport.YOffset()
	beforeView := root.View().Content
	updateRoot(root, keyMsg(tea.KeyPgUp))
	require.Less(t, root.transcript.viewport.YOffset(), before)
	require.NotEqual(t, beforeView, root.View().Content)

	close(release)
	drainEvents(t, root, 1)
	require.False(t, root.busy)
}

func TestRootModel_ScrollDisabledWhenModalVisible(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 40, 10)
	for i := 0; i < 20; i++ {
		root.transcript.AddMessage(chat.Message{Role: "user", Content: "message"})
	}

	req := &selectionRequest{
		title:   "Pick",
		options: []string{"a", "b"},
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})
	require.True(t, root.modal.Active())

	before := root.transcript.viewport.YOffset()
	updateRoot(root, keyMsg(tea.KeyPgUp))
	require.Equal(t, before, root.transcript.viewport.YOffset())
	updateRoot(root, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	require.Equal(t, before, root.transcript.viewport.YOffset())

	updateRoot(root, keyMsg(tea.KeyEscape))
	require.False(t, root.modal.Active())

	updateRoot(root, keyMsg(tea.KeyPgUp))
	require.Less(t, root.transcript.viewport.YOffset(), before)
}

func TestRootModel_ModalConfirmRepliesSelection(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)

	req := &selectionRequest{
		title:   "Pick",
		options: []string{"a", "b"},
		current: 0,
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})
	require.True(t, root.modal.Active())

	updateRoot(root, keyMsg(tea.KeyDown))
	updateRoot(root, keyMsg(tea.KeyEnter))

	require.False(t, root.modal.Active())
	rep := <-req.reply
	require.True(t, rep.ok)
	require.Equal(t, "b", rep.choice)
}

func TestRootModel_ModalEscapeRepliesCanceledSelection(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)

	req := &selectionRequest{
		title:   "Pick",
		options: []string{"a", "b"},
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})
	updateRoot(root, keyMsg(tea.KeyEscape))

	require.False(t, root.modal.Active())
	rep := <-req.reply
	require.False(t, rep.ok)
}

func TestRootModel_ModalCtrlCCancelsSelection(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)

	req := &selectionRequest{
		title:   "Pick",
		options: []string{"a", "b"},
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})
	updateRoot(root, tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))

	require.False(t, root.modal.Active())
	rep := <-req.reply
	require.False(t, rep.ok)
}

func TestRootModel_ModalViewIsFullScreen(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)
	root.transcript.AddMessage(chat.Message{Role: "user", Content: "hidden"})
	root.prompt.textarea.SetValue("also hidden")

	req := &selectionRequest{
		title:   "Pick",
		options: []string{"a", "b"},
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})

	view := root.View()
	require.Contains(t, view.Content, "Pick")
	require.NotContains(t, view.Content, "hidden")
	require.True(t, view.AltScreen)
}

func TestRootModel_CtrlCQuits(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()

	cmd := updateRoot(root, tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	require.NotNil(t, cmd)
	require.IsType(t, tea.QuitMsg{}, cmd())
}

func TestRootModel_CtrlCCancelsActiveTurn(t *testing.T) {
	canceled := make(chan struct{})
	started := make(chan struct{})
	root, queue := newTestRoot(func(ctx context.Context, text string) (chat.ControlResult, error) {
		close(started)
		<-ctx.Done()
		close(canceled)
		return chat.ControlResult{}, ctx.Err()
	})
	defer queue.Close()
	resizeRoot(root, 80, 24)

	cmd := submitPrompt(root, "hello")
	require.NotNil(t, cmd)
	go func() {
		cmd()
	}()
	<-started

	quitCmd := updateRoot(root, tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	require.NotNil(t, quitCmd)
	require.IsType(t, tea.QuitMsg{}, quitCmd())

	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("turn context was not canceled")
	}
}

func TestRootModel_SelectRoundTrip(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)

	type result struct {
		choice string
		ok     bool
		err    error
	}
	resultCh := make(chan result, 1)
	go func() {
		choice, ok, err := root.Select(context.Background(), "Pick", []string{"a", "b"}, 1)
		resultCh <- result{choice, ok, err}
	}()

	ev := nextEvent(t, root)
	require.NotNil(t, ev.selectReq)
	updateRoot(root, eventMsg{ev: ev})
	require.True(t, root.modal.Active())

	updateRoot(root, keyMsg(tea.KeyEnter))
	res := <-resultCh
	require.NoError(t, res.err)
	require.True(t, res.ok)
	require.Equal(t, "b", res.choice)
	require.False(t, root.modal.Active())
}

func TestRootModel_SelectCancellation(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)

	resultCh := make(chan bool, 1)
	go func() {
		_, ok, err := root.Select(context.Background(), "Pick", []string{"a"}, 0)
		resultCh <- ok && err == nil
	}()

	ev := nextEvent(t, root)
	updateRoot(root, eventMsg{ev: ev})
	updateRoot(root, keyMsg(tea.KeyEscape))

	require.False(t, <-resultCh)
	require.False(t, root.modal.Active())
}

func TestPromptInput_Clear(t *testing.T) {
	p := newPromptInput()
	p.Resize(80, promptHeight)
	p.textarea.SetValue("hello")

	p.Clear()
	require.Empty(t, p.Value())
}

func TestPromptInput_Render(t *testing.T) {
	p := newPromptInput()
	p.Resize(80, promptHeight)
	p.textarea.SetValue("draft")

	rendered := p.Render(false)
	require.Contains(t, rendered, "draft")

	renderedBusy := p.Render(true)
	require.Contains(t, renderedBusy, "draft")
	require.Contains(t, renderedBusy, "thinking")
}

func TestEventQueue_waitForEventClosed(t *testing.T) {
	q := NewEventQueue(2)
	q.Close()

	root, _ := newTestRoot(nil)
	root.queue = q

	cmd := root.waitForEvent()
	msg := cmd()
	require.IsType(t, eventsClosedMsg{}, msg)
}

func TestRootModel_OpenSelectionEmptyOptions(t *testing.T) {
	root, queue := newTestRoot(nil)
	resizeRoot(root, 80, 24)
	defer queue.Close()

	req := &selectionRequest{
		title:   "Pick",
		options: []string{},
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})

	require.False(t, root.modal.Active())
	rep := <-req.reply
	require.False(t, rep.ok)
}

func TestRootModel_ReplySelectionNoPending(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()

	root.replySelection(selectionReply{choice: "x", ok: true})
}

func TestSelectionDialog_Confirm(t *testing.T) {
	d := newSelectionDialog()
	d.Open("Test", []string{"a", "b", "c"}, 1)

	choice, ok := d.Confirm()
	require.True(t, ok)
	require.Equal(t, "b", choice)
	require.False(t, d.Active())
}

func TestSelectionDialog_MoveEdgeCases(t *testing.T) {
	d := newSelectionDialog()
	d.Open("Test", []string{"a"}, 0)

	d.Move(-1)
	require.Equal(t, 0, d.index)

	d.Move(5)
	require.Equal(t, 0, d.index)
}

func TestSelectionDialog_RenderFull(t *testing.T) {
	d := newSelectionDialog()
	d.Open("Pick", []string{"a", "b", "c"}, 1)

	rendered := d.Render(80, 24)
	require.Contains(t, rendered, "Pick")
	require.Contains(t, rendered, "a")
	require.Contains(t, rendered, "b")
	require.Contains(t, rendered, "c")
}

func TestRootModel_LayoutEdgeCases(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()

	resizeRoot(root, 0, 0)
	require.Equal(t, 0, root.width)
	require.Equal(t, 0, root.height)

	resizeRoot(root, 80, 24)
	require.Equal(t, 80, root.width)
	require.Equal(t, 24, root.height)

	resizeRoot(root, 10, 10)
	require.Equal(t, 10, root.width)
	require.Equal(t, 10, root.height)
}

func TestTranscript_ResizeEdgeCases(t *testing.T) {
	tr := newTranscript()
	tr.Resize(0, 0)
	require.Equal(t, "", tr.Render())

	tr.Resize(80, 10)
	require.NotEmpty(t, tr.Render())
}

func TestPromptInput_ResizeEdgeCases(t *testing.T) {
	p := newPromptInput()
	p.Resize(0, 0)
	require.Equal(t, "", p.Render(false))

	p.Resize(80, 10)
	require.NotEmpty(t, p.Render(false))
}

func TestRootModel_HandleModalKey_CtrlC(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)

	req := &selectionRequest{
		title:   "Pick",
		options: []string{"a", "b"},
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})
	require.True(t, root.modal.Active())

	updateRoot(root, tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	require.False(t, root.modal.Active())
}

func TestRootModel_HandleNormalKey_Various(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 40, 10)
	addNumberedMessages(root, 5)

	updateRoot(root, keyMsg(tea.KeyHome))
	require.Equal(t, 0, root.transcript.viewport.YOffset())

	updateRoot(root, keyMsg(tea.KeyEnd))
	require.Greater(t, root.transcript.viewport.YOffset(), 0)

	updateRoot(root, keyMsg(tea.KeyUp))
	updateRoot(root, keyMsg(tea.KeyDown))
}

func TestEventQueue_RequestSelectionError(t *testing.T) {
	q := NewEventQueue(2)
	q.Close()

	_, ok, err := q.requestSelection(context.Background(), "title", []string{"a"}, 0)
	require.False(t, ok)
	require.Error(t, err)
}

func TestSelectionDialog_MoveInactive(t *testing.T) {
	d := newSelectionDialog()
	d.Move(5)
	require.Equal(t, 0, d.index)

	d.Open("Test", []string{"a"}, 0)
	d.Close()
	d.Move(5)
	require.Equal(t, 0, d.index)
}

func TestSelectionDialog_ConfirmInactive(t *testing.T) {
	d := newSelectionDialog()
	choice, ok := d.Confirm()
	require.False(t, ok)
	require.Empty(t, choice)

	d.Open("Test", []string{"a"}, 0)
	d.Close()
	choice, ok = d.Confirm()
	require.False(t, ok)
	require.Empty(t, choice)
}

func TestSelectionDialog_RenderInactive(t *testing.T) {
	d := newSelectionDialog()
	require.Equal(t, "", d.Render(80, 24))

	d.Open("Test", []string{"a"}, 0)
	d.Close()
	require.Equal(t, "", d.Render(80, 24))
}

func TestSelectionDialog_RenderZeroSize(t *testing.T) {
	d := newSelectionDialog()
	d.Open("Test", []string{"a", "b"}, 0)
	rendered := d.Render(0, 0)
	require.Contains(t, rendered, "Test")
	require.Contains(t, rendered, "a")
}

func TestRootModel_LayoutSmallHeight(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()

	resizeRoot(root, 80, 7)
	require.Equal(t, 1, root.transcript.viewport.Height())
}

func TestRootModel_Update_MouseMsgModalActive(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)

	req := &selectionRequest{
		title:   "Pick",
		options: []string{"a", "b"},
		reply:   make(chan selectionReply, 1),
	}
	updateRoot(root, eventMsg{ev: event{selectReq: req}})
	require.True(t, root.modal.Active())

	updateRoot(root, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	require.True(t, root.modal.Active())
}

func TestRootModel_Update_EventMsgQuitting(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()
	resizeRoot(root, 80, 24)

	root.quitting = true
	_, cmd := root.Update(eventMsg{ev: event{message: &chat.Message{Role: "user", Content: "test"}}})
	require.Nil(t, cmd)
}

func TestRootModel_Update_EventsClosedMsg(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()

	root.Update(eventsClosedMsg{})
}

func TestRootModel_Update_UnknownMsgIgnored(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()

	_, cmd := root.Update(struct{}{})

	require.Nil(t, cmd)
}

func TestRootModel_Update_EmptyEventNoop(t *testing.T) {
	root, queue := newTestRoot(nil)
	defer queue.Close()

	_, cmd := root.Update(eventMsg{ev: event{}})

	require.NotNil(t, cmd)
}

func TestEventQueue_RequestSelection_NilContext(t *testing.T) {
	q := NewEventQueue(1)
	defer q.Close()
	errCh := make(chan error, 1)
	go func() {
		_, _, err := q.requestSelection(nil, "Pick", []string{"a"}, 0)
		errCh <- err
	}()

	ev := <-q.events
	ev.selectReq.reply <- selectionReply{choice: "a", ok: true}

	require.NoError(t, <-errCh)
}
