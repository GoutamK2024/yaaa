package harness

import (
	"context"

	"github.com/GoutamK2024/yaaa/harness/chat"
	"github.com/GoutamK2024/yaaa/harness/llm"
	"github.com/GoutamK2024/yaaa/harness/tools/registry"
)

const maxToolResultDisplay = 2000

type Selector interface {
	Select(ctx context.Context, title string, options []string, current int) (choice string, ok bool, err error)
}

type Runner interface {
	Run(ctx context.Context) error
}

type Harness struct {
	llm           *llm.Client
	registry      *registry.Registry
	conversations *Conversations
	chat          *chat.Chat
	selector      Selector
	runner        Runner
}

func NewHarness(ctx context.Context, c *chat.Chat, selector Selector, runner Runner, p llm.Provider, registry *registry.Registry, systemPrompt string) (*Harness, error) {
	client, err := llm.NewClient(ctx, p, systemPrompt)
	if err != nil {
		return nil, err
	}

	h := &Harness{
		llm:           client,
		registry:      registry,
		conversations: &Conversations{},
		chat:          c,
		selector:      selector,
		runner:        runner,
	}

	c.RegisterData(h.handleData)
	c.RegisterControl("/exit", h.handleExit)
	c.RegisterControl("/quit", h.handleQuit)
	c.RegisterControl("/help", h.handleHelp)
	c.RegisterControl("/model", h.handleModel)
	c.RegisterControl("/variants", h.handleVariants)
	c.RegisterControl("/compact", h.handleCompaction)

	return h, nil
}

func (h *Harness) Run(ctx context.Context) error {
	return h.runner.Run(ctx)
}

func (h *Harness) handleData(ctx context.Context, c *chat.Chat, msg string) error {
	toolDescriptors := h.registry.GetAllDescriptors()

	h.conversations.AppendUserMessage(msg)

	for {
		resp, err := h.llm.NextMessage(ctx, h.conversations.AllMessages(), toolDescriptors)
		if err != nil {
			h.conversations.Pop()
			return err
		}

		if len(resp.ToolCalls) == 0 {
			h.conversations.AppendAssistantMessage(resp.Message, resp.ToolCalls...)
			c.AddMessage("assistant", resp.Message)
			return nil
		}

		h.conversations.AppendAssistantMessage(resp.Message, resp.ToolCalls...)

		if resp.Message != "" {
			c.AddMessage("assistant", resp.Message)
		}

		for _, tc := range resp.ToolCalls {
			c.AddMessage("tool-call", tc.Name+" "+string(tc.Arguments))

			tool, ok := h.registry.Get(tc.Name)
			if !ok {
				errMsg := "tool not found: " + tc.Name
				h.conversations.AppendToolMessage(errMsg, tc.CallID)
				c.AddMessage("tool-result", tc.Name+": "+errMsg)
				continue
			}
			result, err := tool.Execute(tc.Arguments)
			if err != nil {
				errMsg := "tool execution error: " + err.Error()
				h.conversations.AppendToolMessage(errMsg, tc.CallID)
				c.AddMessage("tool-result", tc.Name+": "+errMsg)
				continue
			}
			h.conversations.AppendToolMessage(result.Content, tc.CallID)
			c.AddMessage("tool-result", tc.Name+": "+truncateForDisplay(result.Content))
		}
	}
}

func truncateForDisplay(s string) string {
	if len(s) <= maxToolResultDisplay {
		return s
	}
	return s[:maxToolResultDisplay] + "... (truncated)"
}

func (h *Harness) handleExit(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) handleQuit(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{ShouldQuit: true}, nil
}

func (h *Harness) handleHelp(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	c.AddMessage("system", "Commands: /exit, /quit, /help, /model [name], /variants [effort|off]")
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

func (h *Harness) handleVariants(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	opts, err := h.llm.Options()
	if err != nil {
		c.AddMessage("system", err.Error())
		return chat.ControlResult{}, nil
	}

	options := make([]string, len(opts.Efforts))
	for i, e := range opts.Efforts {
		options[i] = string(e)
	}

	preselect := 0
	current := h.llm.Effort()
	if current != "" {
		for i, e := range opts.Efforts {
			if e == current {
				preselect = i
				break
			}
		}
	} else if opts.Default != "" {
		for i, e := range opts.Efforts {
			if e == opts.Default {
				preselect = i
				break
			}
		}
	}

	if h.selector == nil {
		c.AddMessage("system", "Selection UI unavailable")
		return chat.ControlResult{}, nil
	}
	choice, ok, err := h.selector.Select(ctx, "Select reasoning effort", options, preselect)
	if err != nil {
		c.AddMessage("system", err.Error())
		return chat.ControlResult{}, nil
	}
	if !ok {
		return chat.ControlResult{}, nil
	}
	for _, e := range opts.Efforts {
		if string(e) == choice {
			h.llm.SetEffort(e)
			if e == llm.ReasoningEffortOff {
				c.AddMessage("system", "Reasoning disabled")
			} else {
				c.AddMessage("system", "Reasoning effort set to: "+string(e))
			}
			break
		}
	}

	return chat.ControlResult{}, nil
}

func (h *Harness) handleCompaction(ctx context.Context, c *chat.Chat, args string) (chat.ControlResult, error) {
	return chat.ControlResult{}, nil
}
