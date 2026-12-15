package chat

import (
	"context"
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

type ControlHandler func(ctx context.Context, c *Chat, args string) (ControlResult, error)
type DataHandler func(ctx context.Context, c *Chat, msg string) error
type MessageEmitter func(Message)

type Chat struct {
	messages    []Message
	emit        MessageEmitter
	dataHandler DataHandler
	controls    map[string]ControlHandler
}

func New(emit MessageEmitter) *Chat {
	return &Chat{
		messages: make([]Message, 0),
		emit:     emit,
		controls: make(map[string]ControlHandler),
	}
}

func (c *Chat) AddMessage(role, content string) {
	msg := Message{
		Role:      role,
		Content:   content,
		Timestamp: time.Now(),
	}
	c.messages = append(c.messages, msg)
	if c.emit != nil {
		c.emit(msg)
	}
}

func (c *Chat) ProcessInput(ctx context.Context, text string) (ControlResult, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return ControlResult{}, nil
	}

	c.AddMessage("user", text)

	if strings.HasPrefix(text, "/") {
		return c.handleCommand(ctx, text)
	}

	if c.dataHandler != nil {
		return ControlResult{}, c.dataHandler(ctx, c, text)
	}
	return ControlResult{}, nil
}

func (c *Chat) handleCommand(ctx context.Context, text string) (ControlResult, error) {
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
	return handler(ctx, c, args)
}

func (c *Chat) RegisterData(h DataHandler) {
	c.dataHandler = h
}

func (c *Chat) RegisterControl(pattern string, h ControlHandler) {
	c.controls[strings.ToLower(pattern)] = h
}

func (c *Chat) Messages() []Message {
	return c.messages
}
