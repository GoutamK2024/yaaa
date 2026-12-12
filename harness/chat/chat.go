package chat

import (
	"strings"
	"time"
)

type Message struct {
	Role      string
	Content   string
	Timestamp time.Time
}

type ControlResult struct {
	ShouldQuit bool
}

type KeyCombo struct {
	Ctrl  bool
	Alt   bool
	Shift bool
	Key   rune
}

type ControlHandler func(chat *Chat, args string) (ControlResult, error)
type DataHandler func(string) error

type Chat struct {
	messages    []Message
	input       string
	err         error
	dataHandler DataHandler
	controls    map[string]ControlHandler
	keyCombos   map[KeyCombo]ControlHandler
}

func New() *Chat {
	return &Chat{
		messages:  make([]Message, 0),
		controls:  make(map[string]ControlHandler),
		keyCombos: make(map[KeyCombo]ControlHandler),
	}
}

func (c *Chat) AddMessage(role, content string) {
	c.messages = append(c.messages, Message{
		Role:      role,
		Content:   content,
		Timestamp: time.Now(),
	})
}

func (c *Chat) ProcessInput(text string) (ControlResult, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return ControlResult{}, nil
	}

	c.AddMessage("user", text)

	if strings.HasPrefix(text, "/") {
		return c.handleCommand(text)
	}

	if c.dataHandler != nil {
		return ControlResult{}, c.dataHandler(text)
	}
	return ControlResult{}, nil
}

func (c *Chat) handleCommand(text string) (ControlResult, error) {
	cmd := text
	args := ""
	if idx := strings.Index(text, " "); idx >= 0 {
		cmd = text[:idx]
		args = strings.TrimSpace(text[idx+1:])
	}

	handler, ok := c.controls[strings.ToLower(cmd)]
	if !ok {
		c.AddMessage("system", "Unknown command: "+cmd)
		return ControlResult{}, nil
	}
	return handler(c, args)
}

func (c *Chat) RegisterData(h func(string) error) {
	c.dataHandler = h
}

func (c *Chat) RegisterControl(pattern string, h ControlHandler) {
	c.controls[strings.ToLower(pattern)] = h
}

func (c *Chat) RegisterKeyCombo(combo KeyCombo, h ControlHandler) {
	c.keyCombos[combo] = h
}

func (c *Chat) Messages() []Message {
	return c.messages
}

func (c *Chat) Input() string {
	return c.input
}

func (c *Chat) SetInput(s string) {
	c.input = s
}

func (c *Chat) AppendInput(s string) {
	c.input += s
}

func (c *Chat) Backspace() {
	if len(c.input) > 0 {
		c.input = c.input[:len(c.input)-1]
	}
}

func (c *Chat) ClearInput() {
	c.input = ""
}

func (c *Chat) Error() error {
	return c.err
}

func (c *Chat) SetError(err error) {
	c.err = err
}

func (c *Chat) ClearError() {
	c.err = nil
}

func (c *Chat) NewView() *View {
	return NewView(c)
}
