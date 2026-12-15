package sarvam

import (
	"context"
	"fmt"
	"net/http"
)

type modelsResponse struct {
	Data []modelObject `json:"data"`
}

type modelObject struct {
	ID            string `json:"id"`
	ContextLength int    `json:"context_length"`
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
