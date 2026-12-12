package harness

import (
	"context"

	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
)

type Harness struct {
	adapter *chat.View
}

func NewHarness(ctx context.Context, l llm.LLM) *Harness {
	c := chat.New()

	c.RegisterData(func(msg string) error {
		req := llm.Request{
			Messages: []llm.Message{
				llm.NewUserMessage(msg),
			},
		}
		resp, err := l.NextMessage(ctx, req)
		if err != nil {
			return err
		}
		c.AddMessage("assistant", resp.Message)
		return nil
	})

	c.RegisterControl("/exit", func(c *chat.Chat, args string) (chat.ControlResult, error) {
		return chat.ControlResult{ShouldQuit: true}, nil
	})
	c.RegisterControl("/quit", func(c *chat.Chat, args string) (chat.ControlResult, error) {
		return chat.ControlResult{ShouldQuit: true}, nil
	})
	c.RegisterControl("/help", func(c *chat.Chat, args string) (chat.ControlResult, error) {
		c.AddMessage("system", "Commands: /exit, /quit, /help, /model [name]")
		return chat.ControlResult{}, nil
	})
	c.RegisterControl("/model", func(c *chat.Chat, args string) (chat.ControlResult, error) {
		if args == "" {
			c.AddMessage("system", "Usage: /model <name>")
		} else {
			c.AddMessage("system", "Model changed to: "+args)
		}
		return chat.ControlResult{}, nil
	})

	c.RegisterKeyCombo(chat.KeyCombo{Ctrl: true, Key: 'c'}, func(c *chat.Chat, args string) (chat.ControlResult, error) {
		return chat.ControlResult{ShouldQuit: true}, nil
	})

	return &Harness{adapter: c.NewView()}
}

func (h *Harness) Start() error {
	return h.adapter.Run()
}

func Start(ctx context.Context, l llm.LLM) error {
	return NewHarness(ctx, l).Start()
}
