package chat

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestView_Chat(t *testing.T) {
	c := New()
	v := NewView(c)
	if v.Chat() != c {
		t.Fatal("Chat() returned wrong chat")
	}
}

func TestView_Init(t *testing.T) {
	c := New()
	v := NewView(c)
	if v.Init() != nil {
		t.Fatal("Init() should return nil")
	}
}

func TestView_Update_WindowSizeMsg_First(t *testing.T) {
	c := New()
	v := NewView(c)
	msg := tea.WindowSizeMsg{Width: 80, Height: 24}
	model, cmd := v.Update(msg)
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(WindowSizeMsg) should return nil cmd")
	}
	if !v.ready {
		t.Fatal("view should be ready after WindowSizeMsg")
	}
	if v.viewport.Width() != 80 {
		t.Fatalf("viewport width = %d, want 80", v.viewport.Width())
	}
	if v.viewport.Height() != 21 {
		t.Fatalf("viewport height = %d, want 21", v.viewport.Height())
	}
}

func TestView_Update_WindowSizeMsg_Repeated(t *testing.T) {
	c := New()
	v := NewView(c)
	msg1 := tea.WindowSizeMsg{Width: 80, Height: 24}
	v.Update(msg1)
	if !v.ready {
		t.Fatal("view should be ready after first WindowSizeMsg")
	}

	msg2 := tea.WindowSizeMsg{Width: 100, Height: 30}
	model, cmd := v.Update(msg2)
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(WindowSizeMsg) should return nil cmd")
	}
	if v.viewport.Width() != 100 {
		t.Fatalf("viewport width = %d, want 100", v.viewport.Width())
	}
	if v.viewport.Height() != 27 {
		t.Fatalf("viewport height = %d, want 27", v.viewport.Height())
	}
}

func TestView_Update_KeyUp(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyUp}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(KeyUp) should return nil cmd")
	}
}

func TestView_Update_KeyDown(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(KeyDown) should return nil cmd")
	}
}

func TestView_Update_KeyPgUp(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyPgUp}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(KeyPgUp) should return nil cmd")
	}
}

func TestView_Update_KeyPgDown(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyPgDown}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(KeyPgDown) should return nil cmd")
	}
}

func TestView_Update_KeyHome(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyHome}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(KeyHome) should return nil cmd")
	}
}

func TestView_Update_KeyEnd(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(KeyEnd) should return nil cmd")
	}
	if !v.atBottom {
		t.Fatal("atBottom should be true after KeyEnd")
	}
}

func TestView_Update_KeyEnterShift(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.SetInput("hello")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter, Mod: tea.ModShift}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(Shift+Enter) should return nil cmd")
	}
	if v.chat.Input() != "hello\n" {
		t.Fatalf("input = %q, want %q", v.chat.Input(), "hello\n")
	}
}

func TestView_Update_KeyEnter_Empty(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.SetInput("")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(Enter empty) should return nil cmd")
	}
}

func TestView_Update_KeyEnter_WithDataHandler(t *testing.T) {
	c := New()
	var called bool
	c.RegisterData(func(ctx context.Context, msg string) error {
		called = true
		if msg != "test" {
			t.Fatalf("data handler got %q, want %q", msg, "test")
		}
		return nil
	})
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.SetInput("test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(Enter) should return nil cmd")
	}
	if !called {
		t.Fatal("data handler not called")
	}
	if v.chat.Input() != "" {
		t.Fatalf("input should be cleared, got %q", v.chat.Input())
	}
}

func TestView_Update_KeyEnter_ShouldQuit(t *testing.T) {
	c := New()
	c.RegisterData(func(ctx context.Context, msg string) error {
		return nil
	})
	c.RegisterControl("/quit", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		return ControlResult{ShouldQuit: true}, nil
	})
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.SetInput("/quit")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd == nil {
		t.Fatal("Update(Enter with /quit) should return tea.Quit cmd")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("cmd() returned %T, want tea.QuitMsg", msg)
	}
}

func TestView_Update_KeyEnter_Error(t *testing.T) {
	c := New()
	c.RegisterData(func(ctx context.Context, msg string) error {
		return errTest
	})
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.SetInput("test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(Enter with error) should return nil cmd")
	}
	if v.chat.Error() != errTest {
		t.Fatalf("Error() = %v, want errTest", v.chat.Error())
	}
}

func TestView_Update_KeyBackspace(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.SetInput("hello")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyBackspace}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(Backspace) should return nil cmd")
	}
	if v.chat.Input() != "hell" {
		t.Fatalf("input = %q, want %q", v.chat.Input(), "hell")
	}
}

func TestView_Update_KeyBackspaceEmpty(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.SetInput("")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyBackspace}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(Backspace empty) should return nil cmd")
	}
	if v.chat.Input() != "" {
		t.Fatalf("input = %q, want empty", v.chat.Input())
	}
}

func TestView_Update_CtrlC(t *testing.T) {
	c := New()
	c.RegisterControl("/quit", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		return ControlResult{ShouldQuit: true}, nil
	})
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd == nil {
		t.Fatal("Update(Ctrl+C) should return tea.Quit cmd")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("cmd() returned %T, want tea.QuitMsg", msg)
	}
}

func TestView_Update_CtrlC_NoQuitHandler(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(Ctrl+C without handler) should return nil cmd")
	}
}

func TestView_Update_PrintableText(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.SetInput("hel")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: 'l', Text: "l"}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(printable) should return nil cmd")
	}
	if v.chat.Input() != "hell" {
		t.Fatalf("input = %q, want %q", v.chat.Input(), "hell")
	}
}

func TestView_Update_DefaultKey(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyLeft}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(default key) should return nil cmd")
	}
}

func TestView_Update_MouseWheelUp(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.MouseWheelMsg(tea.Mouse{X: 10, Y: 5, Button: tea.MouseWheelUp}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(MouseWheelUp) should return nil cmd")
	}
}

func TestView_Update_MouseWheelDown(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.MouseWheelMsg(tea.Mouse{X: 10, Y: 5, Button: tea.MouseWheelDown}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(MouseWheelDown) should return nil cmd")
	}
}

func TestView_Update_OtherMouse(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	model, cmd := v.Update(tea.MouseClickMsg(tea.Mouse{X: 10, Y: 5, Button: tea.MouseLeft}))
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(other mouse) should return nil cmd")
	}
}

func TestView_Update_GenericMsg(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	type customMsg struct{}
	model, cmd := v.Update(customMsg{})
	if model != v {
		t.Fatal("Update returned different model")
	}
	if cmd != nil {
		t.Fatal("Update(generic msg) should return nil cmd")
	}
}

func TestView_CheckAtBottom(t *testing.T) {
	c := New()
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.chat.AddMessage("user", "test")
	v.checkAtBottom()
	if !v.atBottom {
		t.Fatal("atBottom should be true after checkAtBottom with fresh content")
	}
}

func TestView_UpdateViewport(t *testing.T) {
	c := New()
	c.AddMessage("user", "hello")
	c.AddMessage("assistant", "world")
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v.updateViewport()
	content := v.viewport.View()
	if len(content) == 0 {
		t.Fatal("viewport content should not be empty")
	}
}

func TestView_View_NotReady(t *testing.T) {
	c := New()
	v := NewView(c)
	view := v.View()
	if view.Content != "Loading..." {
		t.Fatalf("View() Content = %q, want %q", view.Content, "Loading...")
	}
}

func TestView_View_Ready(t *testing.T) {
	c := New()
	c.AddMessage("user", "hello")
	v := NewView(c)
	v.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	view := v.View()
	if view.Content == "" {
		t.Fatal("View() Content should not be empty")
	}
}

func TestView_Run_Success(t *testing.T) {
	c := New()
	v := NewView(c)
	v.newProgram = func(m tea.Model) programRunner {
		return &fakeProgramRunner{err: nil}
	}

	err := v.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() unexpected error: %v", err)
	}
}

func TestView_Run_Error(t *testing.T) {
	c := New()
	v := NewView(c)
	v.newProgram = func(m tea.Model) programRunner {
		return &fakeProgramRunner{err: errTest}
	}

	err := v.Run(context.Background())
	if err != errTest {
		t.Fatalf("Run() expected errTest, got %v", err)
	}
}

type fakeProgramRunner struct {
	model tea.Model
	err   error
}

func (f *fakeProgramRunner) Run() (tea.Model, error) {
	return f.model, f.err
}
