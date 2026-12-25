package read_file

import (
	"encoding/json"
	"os"

	"github.com/GoutamK2024/yaaa/harness/tools"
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

func (r ReadFile) Description() tools.Descriptor {
	return tools.Descriptor{
		Name:        r.Name(),
		Description: "Read contents of a file",
		InputSchema: json.RawMessage(readFileSchema),
	}
}

func (r ReadFile) Execute(cmd json.RawMessage) (tools.ToolResult, error) {
	if err := tools.ValidateArgs(json.RawMessage(readFileSchema), cmd); err != nil {
		return tools.ToolResult{}, err
	}

	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return tools.ToolResult{}, err
	}

	content, err := os.ReadFile(args.Path)
	if err != nil {
		return tools.ToolResult{}, err
	}

	result, _ := json.Marshal(map[string]any{
		"content": string(content),
	})
	return tools.ToolResult{Content: string(result)}, nil
}
