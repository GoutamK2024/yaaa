package harness

import (
	"context"

	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
)

type Harness struct {
	llm      llm.LLM
	registry *toolspkg.Registry
	memory   *Memory
}

func NewHarness(c *chat.Chat, l llm.LLM, registry *toolspkg.Registry) *Harness {
	h := &Harness{
		llm:      l,
		registry: registry,
		memory:   &Memory{},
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
	toolDescriptors := h.registry.GetAllDescriptors()

	h.memory.AppendUserMessage(msg)

	req := llm.Request{
		Messages: h.memory.AllMessages(),
		Tools:    toolDescriptors,
	}

	for {
		resp, err := h.llm.NextMessage(ctx, req)
		if err != nil {
			h.memory.Pop()
			return err
		}

		if len(resp.ToolCalls) == 0 {
			h.memory.AppendAssistantMessage(resp.Message, resp.ToolCalls...)
			c.AddMessage("assistant", resp.Message)
			return nil
		}

		h.memory.AppendAssistantMessage(resp.Message, resp.ToolCalls...)

		for _, tc := range resp.ToolCalls {
			tool, ok := h.registry.Get(tc.Name)
			if !ok {
				h.memory.AppendToolMessage("tool not found: "+tc.Name, tc.CallID)
				continue
			}
			result, err := tool.Execute(tc.Arguments)
			if err != nil {
				h.memory.AppendToolMessage("tool execution error: "+err.Error(), tc.CallID)
				continue
			}
			h.memory.AppendToolMessage(result.Content, tc.CallID)
		}

		req = llm.Request{
			Messages: h.memory.AllMessages(),
			Tools:    toolDescriptors,
		}
	}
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
