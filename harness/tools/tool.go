package tools

import (
	"encoding/json"

	"github.com/GoutamK2024/yaaa/harness/tools/validate"
)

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

// ValidateArgs validates tool arguments against a JSON schema.
func ValidateArgs(schema json.RawMessage, args json.RawMessage) error {
	return validate.ValidateArgs(schema, args)
}
