package harness

import (
	"context"
	"fmt"

	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
)

type Harness struct {
	adapter *chat.View
	llm     llm.LLM
	tools   []toolspkg.Tool
}

func NewHarness(l llm.LLM, tools []toolspkg.Tool) *Harness {
	h := &Harness{
		llm:   l,
		tools: tools,
	}
	c := chat.New()

	c.RegisterData(h.handleData)
	c.RegisterControl("/exit", h.handleExit)
	c.RegisterControl("/quit", h.handleQuit)
	c.RegisterControl("/help", h.handleHelp)
	c.RegisterControl("/model", h.handleModel)
	c.RegisterKeyCombo(chat.KeyCombo{Ctrl: true, Key: 'c'}, h.handleCtrlC)

	h.adapter = c.NewView()
	return h
}

func (h *Harness) handleData(ctx context.Context, msg string) error {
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
	h.adapter.Chat().AddMessage("assistant", resp.Message)
	return nil
}

func (h *Harness) handleExit(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	fmt.Printf("DEBUG handleExit called\n")
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) handleQuit(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	fmt.Printf("DEBUG handleQuit called\n")
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) handleHelp(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	fmt.Printf("DEBUG handleHelp called\n")
	h.adapter.Chat().AddMessage("system", "Commands: /exit, /quit, /help, /model [name]")
	return chat.ControlResult{}, nil
}

func (h *Harness) handleModel(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	fmt.Printf("DEBUG handleModel called with args=%s\n", args)
	if args == "" {
		h.adapter.Chat().AddMessage("system", "Usage: /model <name>")
	} else {
		h.adapter.Chat().AddMessage("system", "Model changed to: "+args)
	}
	return chat.ControlResult{}, nil
}

func (h *Harness) handleCtrlC(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	fmt.Printf("DEBUG handleCtrlC called\n")
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) Start(ctx context.Context) error {
	fmt.Printf("DEBUG Start called\n")
	return h.adapter.Run(ctx)
}

func Start(ctx context.Context, l llm.LLM, tools []toolspkg.Tool) error {
	return NewHarness(l, tools).Start(ctx)
}
