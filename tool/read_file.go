package tool

import (
	"encoding/json"
	"errors"
	"os"

	toolpkg "ai_agent/harness/tools"
)

type ReadFile struct{}

func NewReadFile() ReadFile {
	return ReadFile{}
}

func (r ReadFile) Name() string {
	return "read_file"
}

func (r ReadFile) Description() toolpkg.Descriptor {
	schema, _ := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "File path to read",
			},
		},
		"required": []string{"path"},
	})
	return toolpkg.Descriptor{
		Name:        r.Name(),
		Description: "Read contents of a file",
		InputSchema: json.RawMessage(schema),
	}
}

func (r ReadFile) Execute(cmd json.RawMessage) (toolpkg.ToolResult, error) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return toolpkg.ToolResult{}, err
	}
	if args.Path == "" {
		return toolpkg.ToolResult{}, errors.New("path is required")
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
