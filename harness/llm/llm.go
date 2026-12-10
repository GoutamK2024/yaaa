package llm

import "context"

type Request string
type Response string

type LLM interface {
	Execute(ctx context.Context, request Request) (response Response, err error)
}
