package harness

import "encoding/json"

type Descriptor struct {
	Name        string
	Description string
	InputSchema json.RawMessage
}

type ToolResult struct {
	Content string
}

type Tool interface {
	Name() string
	Description() Descriptor
	Execute(json.RawMessage) (ToolResult, error)
}
