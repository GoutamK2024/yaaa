package llm

import (
	"context"
	"errors"

	toolpkg "github.com/GoutamK2024/yaaa/harness/tools"
)

var ErrNoReasoningOptions = errors.New("No reasoning variants available for current model")

type Client struct {
	provider     Provider
	effort       ReasoningEffort
	options      ReasoningOptions
	systemPrompt string
}

func NewClient(ctx context.Context, p Provider, systemPrompt string) (*Client, error) {
	opts, err := p.ReasoningOptions(ctx)
	if err != nil {
		return nil, err
	}
	return &Client{
		provider:     p,
		options:      opts,
		systemPrompt: systemPrompt,
	}, nil
}

func (c *Client) NextMessage(ctx context.Context, messages []Message, tools []toolpkg.Descriptor) (Response, error) {
	msgs := messages
	if c.systemPrompt != "" {
		msgs = append([]Message{NewSystemMessage(c.systemPrompt)}, messages...)
	}
	req := Request{
		Messages:        msgs,
		Tools:           tools,
		ReasoningEffort: c.effort,
	}
	return c.provider.NextMessage(ctx, req)
}

func (c *Client) Options() (ReasoningOptions, error) {
	if len(c.options.Efforts) == 0 {
		return ReasoningOptions{}, ErrNoReasoningOptions
	}
	return c.options, nil
}

func (c *Client) Effort() ReasoningEffort {
	return c.effort
}

func (c *Client) SetEffort(e ReasoningEffort) {
	c.effort = e
}
