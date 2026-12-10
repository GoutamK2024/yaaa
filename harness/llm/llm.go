package llm

import (
	"context"

	toolpkg "ai_agent/harness/tools"
)

type Request struct {
	message []string
	tools   []toolpkg.Descriptor
}
type Response string

type LLM interface {
	Execute(ctx context.Context, request Request) (response Response, err error)
}
