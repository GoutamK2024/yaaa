package harness

import (
	"context"

	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
)

type Harness struct {
	llm   llm.LLM
	tools []toolspkg.Tool
}

func NewHarness(c *chat.Chat, l llm.LLM, tools []toolspkg.Tool) *Harness {
	h := &Harness{
		llm:   l,
		tools: tools,
	}

	c.RegisterData(h.handleData)
	c.RegisterControl("/exit", h.handleExit)
	c.RegisterControl("/quit", h.handleQuit)
	c.RegisterControl("/help", h.handleHelp)
	c.RegisterControl("/model", h.handleModel)
	c.RegisterKeyCombo(chat.KeyCombo{Ctrl: true, Key: 'c'}, h.handleCtrlC)

	return h
}

func (h *Harness) handleData(ctx context.Context, c *chat.Chat, msg string) error {
	// Collect tool descriptors from registered tools
	var toolDescriptors []toolspkg.Descriptor
	for _, t := range h.tools {
		toolDescriptors = append(toolDescriptors, t.Description())
	}

	req := llm.Request{
		Messages: []llm.Message{
			llm.NewUserMessage(msg),
		},
		Tools: toolDescriptors,
	}
	resp, err := h.llm.NextMessage(ctx, req)
	if err != nil {
		return err
	}
	c.AddMessage("assistant", resp.Message)
	return nil
}

func (h *Harness) handleExit(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) handleQuit(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) handleHelp(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	c.AddMessage("system", "Commands: /exit, /quit, /help, /model [name]")
	return chat.ControlResult{}, nil
}

func (h *Harness) handleModel(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	if args == "" {
		c.AddMessage("system", "Usage: /model <name>")
	} else {
		c.AddMessage("system", "Model changed to: "+args)
	}
	return chat.ControlResult{}, nil
}

func (h *Harness) handleCtrlC(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{ShouldQuit: true}, nil
}
