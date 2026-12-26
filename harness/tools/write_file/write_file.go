package write_file

import (
	"encoding/json"
	"os"

	"github.com/GoutamK2024/yaaa/harness/tools"
)

const writeFileSchema = `{
	"type": "object",
	"properties": {
		"path": {
			"type": "string",
			"description": "File path to write"
		},
		"content": {
			"type": "string",
			"description": "Content to write to the file"
		}
	},
	"required": ["path", "content"],
	"additionalProperties": false
}`

type WriteFile struct{}

func NewWriteFile() WriteFile {
	return WriteFile{}
}

func (w WriteFile) Name() string {
	return "write_file"
}

func (w WriteFile) Description() tools.Descriptor {
	return tools.Descriptor{
		Name:        w.Name(),
		Description: "Write content to a file",
		InputSchema: json.RawMessage(writeFileSchema),
	}
}

func (w WriteFile) Execute(cmd json.RawMessage) (tools.ToolResult, error) {
	if err := tools.ValidateArgs(json.RawMessage(writeFileSchema), cmd); err != nil {
		return tools.ToolResult{}, err
	}

	var args struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return tools.ToolResult{}, err
	}

	if err := os.WriteFile(args.Path, []byte(args.Content), 0o644); err != nil {
		return tools.ToolResult{}, err
	}

	result, _ := json.Marshal(map[string]any{
		"success": true,
		"path":    args.Path,
	})
	return tools.ToolResult{Content: string(result)}, nil
}
