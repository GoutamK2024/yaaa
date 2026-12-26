package sarvam

import (
	"context"
	"fmt"
	"net/http"

	"github.com/GoutamK2024/yaaa/harness/llm"
)

type modelsResponse struct {
	Data []modelObject `json:"data"`
}

type modelReasoning struct {
	Efforts       []string `json:"efforts,omitempty"`
	DefaultEffort string   `json:"default_effort,omitempty"`
	CanDisable    bool     `json:"can_disable,omitempty"`
}

type modelObject struct {
	ID            string          `json:"id"`
	ContextLength int             `json:"context_length"`
	Reasoning     *modelReasoning `json:"reasoning,omitempty"`
}

func (c *Client) ContextWindow(ctx context.Context) (int, error) {
	var modelsResp modelsResponse
	if err := c.doJSON(ctx, http.MethodGet, "/v2/models", nil, &modelsResp); err != nil {
		return 0, err
	}

	for _, m := range modelsResp.Data {
		if m.ID == c.model {
			if m.ContextLength <= 0 {
				return 0, fmt.Errorf("invalid context length for model %q", c.model)
			}
			return m.ContextLength, nil
		}
	}

	return 0, fmt.Errorf("model not found: %s", c.model)
}

func (c *Client) ReasoningOptions(ctx context.Context) (llm.ReasoningOptions, error) {
	var modelsResp modelsResponse
	if err := c.doJSON(ctx, http.MethodGet, "/v2/models", nil, &modelsResp); err != nil {
		return llm.ReasoningOptions{}, err
	}

	for _, m := range modelsResp.Data {
		if m.ID == c.model {
			if m.Reasoning == nil {
				return llm.ReasoningOptions{}, nil
			}
			efforts := m.Reasoning.Efforts
			if len(efforts) == 0 {
				return llm.ReasoningOptions{}, nil
			}
			effortsEff := make([]llm.ReasoningEffort, len(efforts))
			for i, e := range efforts {
				effortsEff[i] = llm.ReasoningEffort(e)
			}
			if m.Reasoning.CanDisable {
				effortsEff = append(effortsEff, llm.ReasoningEffortOff)
			}
			return llm.ReasoningOptions{
				Efforts: effortsEff,
				Default: llm.ReasoningEffort(m.Reasoning.DefaultEffort),
			}, nil
		}
	}

	return llm.ReasoningOptions{}, fmt.Errorf("model not found: %s", c.model)
}
