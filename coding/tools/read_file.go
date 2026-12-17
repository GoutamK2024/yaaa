package tools

import (
	"encoding/json"
	"os"

	toolpkg "ai_agent/harness/tools"
)

const readFileSchema = `{
	"type": "object",
	"properties": {
		"path": {
			"type": "string",
			"description": "File path to read"
		}
	},
	"required": ["path"],
	"additionalProperties": false
}`

type ReadFile struct{}

func NewReadFile() ReadFile {
	return ReadFile{}
}

func (r ReadFile) Name() string {
	return "read_file"
}

func (r ReadFile) Description() toolpkg.Descriptor {
	return toolpkg.Descriptor{
		Name:        r.Name(),
		Description: "Read contents of a file",
		InputSchema: json.RawMessage(readFileSchema),
	}
}

func (r ReadFile) Execute(cmd json.RawMessage) (toolpkg.ToolResult, error) {
	if err := toolpkg.ValidateArgs(json.RawMessage(readFileSchema), cmd); err != nil {
		return toolpkg.ToolResult{}, err
	}

	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return toolpkg.ToolResult{}, err
	}

	content, err := os.ReadFile(args.Path)
	if err != nil {
		return toolpkg.ToolResult{}, err
	}

	result, _ := json.Marshal(map[string]any{
		"content": string(content),
	})
	return toolpkg.ToolResult{Content: string(result)}, nil
}
