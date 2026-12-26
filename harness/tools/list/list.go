package list

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/GoutamK2024/yaaa/harness/tools"
)

const listFilesSchema = `{
	"type": "object",
	"properties": {
		"path": {
			"type": "string",
			"description": "Directory path to list"
		}
	},
	"required": ["path"],
	"additionalProperties": false
}`

type FileList struct{}

func NewList() FileList {
	return FileList{}
}

func (l FileList) Name() string {
	return "list_files"
}

func (l FileList) Description() tools.Descriptor {
	return tools.Descriptor{
		Name:        l.Name(),
		Description: "List files in a directory",
		InputSchema: json.RawMessage(listFilesSchema),
	}
}

type fileQuery struct {
	path string
	err  error
}

func (l FileList) Execute(cmd json.RawMessage) (tools.ToolResult, error) {
	if err := tools.ValidateArgs(json.RawMessage(listFilesSchema), cmd); err != nil {
		return tools.ToolResult{}, err
	}

	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return tools.ToolResult{}, err
	}
	if args.Path == "" {
		return tools.ToolResult{}, errors.New("path is required")
	}

	files, err := (&fileQuery{path: args.Path}).
		requireDir().
		execute()
	if err != nil {
		return tools.ToolResult{}, err
	}

	result, _ := json.Marshal(map[string]any{"files": files})
	return tools.ToolResult{Content: string(result)}, nil
}

func (q *fileQuery) requireDir() *fileQuery {
	info, err := os.Stat(q.path)
	if err != nil {
		q.err = err
		return q
	}
	if !info.IsDir() {
		q.err = errors.New("path is not a directory")
	}
	return q
}

func (q *fileQuery) execute() ([]string, error) {
	if q.err != nil {
		return nil, q.err
	}

	entries, err := os.ReadDir(q.path)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		files = append(files, e.Name())
	}

	return files, nil
}
