package harness

import (
	"context"

	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
)

type Harness struct {
	adapter *chat.View
	llm     llm.LLM
}

func NewHarness(l llm.LLM) *Harness {
	h := &Harness{
		llm: l,
	}
	c := chat.New()

	c.RegisterData(h.handleData)
	c.RegisterControl("/exit", h.handleExit)
	c.RegisterControl("/quit", h.handleQuit)
	c.RegisterControl("/help", h.handleHelp)
	c.RegisterControl("/model", h.handleModel)
	c.RegisterKeyCombo(chat.KeyCombo{Ctrl: true, Key: 'c'}, h.handleCtrlC)

	return &Harness{adapter: c.NewView()}
}

func (h *Harness) handleData(ctx context.Context, msg string) error {
	req := llm.Request{
		Messages: []llm.Message{
			llm.NewUserMessage(msg),
		},
	}
	resp, err := h.llm.NextMessage(ctx, req)
	if err != nil {
		return err
	}
	h.adapter.Chat().AddMessage("assistant", resp.Message)
	return nil
}

func (h *Harness) handleExit(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) handleQuit(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) handleHelp(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	h.adapter.Chat().AddMessage("system", "Commands: /exit, /quit, /help, /model [name]")
	return chat.ControlResult{}, nil
}

func (h *Harness) handleModel(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	if args == "" {
		h.adapter.Chat().AddMessage("system", "Usage: /model <name>")
	} else {
		h.adapter.Chat().AddMessage("system", "Model changed to: "+args)
	}
	return chat.ControlResult{}, nil
}

func (h *Harness) handleCtrlC(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) Start(ctx context.Context) error {
	return h.adapter.Run(ctx)
}

func Start(ctx context.Context, l llm.LLM) error {
	return NewHarness(l).Start(ctx)
}
