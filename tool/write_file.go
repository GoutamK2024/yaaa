package tool

import (
	"encoding/json"
	"errors"
	"os"

	toolpkg "ai_agent/harness/tools"
)

type WriteFile struct{}

func NewWriteFile() WriteFile {
	return WriteFile{}
}

func (w WriteFile) Name() string {
	return "write_file"
}

func (w WriteFile) Description() toolpkg.Descriptor {
	schema, _ := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "File path to write",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "Content to write to the file",
			},
		},
		"required": []string{"path", "content"},
	})
	return toolpkg.Descriptor{
		Name:        w.Name(),
		Description: "Write content to a file",
		InputSchema: json.RawMessage(schema),
	}
}

func (w WriteFile) Execute(cmd json.RawMessage) (toolpkg.ToolResult, error) {
	var args struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return toolpkg.ToolResult{}, err
	}
	if args.Path == "" {
		return toolpkg.ToolResult{}, errors.New("path is required")
	}

	if err := os.WriteFile(args.Path, []byte(args.Content), 0o644); err != nil {
		return toolpkg.ToolResult{}, err
	}

	result, _ := json.Marshal(map[string]any{
		"success": true,
		"path":    args.Path,
	})
	return toolpkg.ToolResult{Content: string(result)}, nil
}
