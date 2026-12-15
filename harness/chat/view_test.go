package chat

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func newView(c *Chat) *View {
	return NewView(c)
}

func viewWithSize(t *testing.T, c *Chat, width, height int) *View {
	v := newView(c)
	v.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return v
}

func viewReady(t *testing.T, c *Chat) *View {
	return viewWithSize(t, c, 80, 24)
}

func TestView_Chat(t *testing.T) {
	c := newChat()
	v := newView(c)

	require.Equal(t, c, v.Chat())
}

func TestView_Init(t *testing.T) {
	c := newChat()
	v := newView(c)

	require.Nil(t, v.Init())
}

func TestView_Update_WindowSizeMsg_First(t *testing.T) {
	c := newChat()
	v := newView(c)
	msg := tea.WindowSizeMsg{Width: 80, Height: 24}

	model, cmd := v.Update(msg)

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.True(t, v.ready)
	require.Equal(t, 80, v.viewport.Width())
	require.Equal(t, 24, v.viewport.Height()+lipgloss.Height(v.renderInput()))
}

func TestView_Update_WindowSizeMsg_Repeated(t *testing.T) {
	c := newChat()
	v := newView(c)
	msg1 := tea.WindowSizeMsg{Width: 80, Height: 24}
	v.Update(msg1)
	require.True(t, v.ready)

	msg2 := tea.WindowSizeMsg{Width: 100, Height: 30}
	model, cmd := v.Update(msg2)

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.Equal(t, 100, v.viewport.Width())
	require.Equal(t, 30, v.viewport.Height()+lipgloss.Height(v.renderInput()))
}

func TestView_Update_KeyUp(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyUp}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_KeyDown(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_KeyPgUp(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyPgUp}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_KeyPgDown(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyPgDown}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_KeyHome(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyHome}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_KeyEnd(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.True(t, v.atBottom)
}

func TestView_Update_KeyEnterShift(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.SetInput("hello")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter, Mod: tea.ModShift}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.Equal(t, "hello\n", v.chat.Input())
}

func TestView_Update_KeyEnterShift_ResizesViewport(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.SetInput("hello")
	before := v.viewport.Height()

	v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter, Mod: tea.ModShift}))

	require.Equal(t, before-1, v.viewport.Height())
	require.Equal(t, 24, v.viewport.Height()+lipgloss.Height(v.renderInput()))
}

func TestView_Update_KeyEnter_Empty(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.SetInput("")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_KeyEnter_WithDataHandler(t *testing.T) {
	c := newChat()
	var called bool
	c.RegisterData(func(ctx context.Context, c *Chat, msg string) error {
		called = true
		require.Equal(t, "test", msg)
		return nil
	})
	v := viewReady(t, c)
	v.chat.SetInput("test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.True(t, called)
	require.Empty(t, v.chat.Input())
}

func TestView_Update_KeyEnter_ShouldQuit(t *testing.T) {
	c := newChat()
	c.RegisterData(func(ctx context.Context, c *Chat, msg string) error { return nil })
	c.RegisterControl("/quit", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		return ControlResult{ShouldQuit: true}, nil
	})
	v := viewReady(t, c)
	v.chat.SetInput("/quit")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	require.Equal(t, v, model)
	require.NotNil(t, cmd)
	msg := cmd()
	require.IsType(t, tea.QuitMsg{}, msg)
}

func TestView_Update_KeyEnter_Error(t *testing.T) {
	c := newChat()
	c.RegisterData(func(ctx context.Context, c *Chat, msg string) error { return errTest })
	v := viewReady(t, c)
	v.chat.SetInput("test")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.Equal(t, errTest, v.chat.Error())
}

func TestView_Update_KeyBackspace(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.SetInput("hello")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyBackspace}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.Equal(t, "hell", v.chat.Input())
}

func TestView_Update_KeyBackspaceEmpty(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.SetInput("")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyBackspace}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.Empty(t, v.chat.Input())
}

func TestView_Update_CtrlC(t *testing.T) {
	c := newChat()
	c.RegisterControl("/quit", func(ctx context.Context, chat *Chat, args string) (ControlResult, error) {
		return ControlResult{ShouldQuit: true}, nil
	})
	v := viewReady(t, c)

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))

	require.Equal(t, v, model)
	require.NotNil(t, cmd)
	msg := cmd()
	require.IsType(t, tea.QuitMsg{}, msg)
}

func TestView_Update_CtrlC_NoQuitHandler(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_PrintableText(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.SetInput("hel")

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: 'l', Text: "l"}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
	require.Equal(t, "hell", v.chat.Input())
}

func TestView_Update_DefaultKey(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)

	model, cmd := v.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyLeft}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_MouseWheelUp(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.MouseWheelMsg(tea.Mouse{X: 10, Y: 5, Button: tea.MouseWheelUp}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_MouseWheelDown(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	model, cmd := v.Update(tea.MouseWheelMsg(tea.Mouse{X: 10, Y: 5, Button: tea.MouseWheelDown}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_OtherMouse(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)

	model, cmd := v.Update(tea.MouseClickMsg(tea.Mouse{X: 10, Y: 5, Button: tea.MouseLeft}))

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_Update_GenericMsg(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)

	type customMsg struct{}
	model, cmd := v.Update(customMsg{})

	require.Equal(t, v, model)
	require.Nil(t, cmd)
}

func TestView_CheckAtBottom(t *testing.T) {
	c := newChat()
	v := viewReady(t, c)
	v.chat.AddMessage("user", "test")

	v.checkAtBottom()

	require.True(t, v.atBottom)
}

func TestView_UpdateViewport(t *testing.T) {
	c := newChat()
	c.AddMessage("user", "hello")
	c.AddMessage("assistant", "world")
	v := viewReady(t, c)

	v.updateViewport()

	content := v.viewport.View()
	require.NotEmpty(t, content)
}

func TestView_View_NotReady(t *testing.T) {
	c := newChat()
	v := newView(c)

	view := v.View()

	require.Equal(t, "Loading...", view.Content)
	require.True(t, view.AltScreen)
}

func TestView_SyncLayout_NotReady(t *testing.T) {
	c := newChat()
	v := newView(c)
	v.height = 24
	v.syncLayout()
	require.Equal(t, 0, v.viewport.Width())
}

func TestView_UpdateViewport_NotAtBottom(t *testing.T) {
	c := newChat()
	c.AddMessage("user", "hello")
	v := viewReady(t, c)
	v.atBottom = false
	v.updateViewport()
	require.False(t, v.atBottom)
}

func TestView_UpdateViewport_RendersRoles(t *testing.T) {
	c := newChat()
	c.AddMessage("user", "u1")
	c.AddMessage("assistant", "a1")
	c.AddMessage("tool-call", "t1")
	c.AddMessage("tool-result", "r1")
	c.AddMessage("system", "s1")
	v := viewReady(t, c)
	v.atBottom = true

	v.updateViewport()

	content := v.viewport.View()
	require.Contains(t, content, "You: u1")
	require.Contains(t, content, "Assistant: a1")
	require.Contains(t, content, "Tool call: t1")
	require.Contains(t, content, "Tool result: r1")
	require.Contains(t, content, "System: s1")
}

func TestView_View_Ready(t *testing.T) {
	c := newChat()
	c.AddMessage("user", "hello")
	v := viewReady(t, c)

	view := v.View()

	require.NotEmpty(t, view.Content)
	require.True(t, view.AltScreen)
}

func TestView_Run_Success(t *testing.T) {
	c := newChat()
	v := newView(c)
	v.newProgram = func(tea.Model) (tea.Model, error) { return nil, nil }

	err := v.Run(context.Background())

	require.NoError(t, err)
}

func TestView_Run_Error(t *testing.T) {
	c := newChat()
	v := newView(c)
	v.newProgram = func(tea.Model) (tea.Model, error) { return nil, errTest }

	err := v.Run(context.Background())

	require.Equal(t, errTest, err)
}
