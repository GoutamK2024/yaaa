package tool

import (
	"encoding/json"
	"errors"
	"os"

	harness "ai_agent/harness/tools"
)

type FileList struct{}

func NewList() FileList {
	return FileList{}
}

func (l FileList) Name() string {
	return "list_files"
}

func (l FileList) Description() harness.Descriptor {
	schema, _ := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "Directory path to list",
			},
		},
		"required": []string{"path"},
	})
	return harness.Descriptor{
		Name:        l.Name(),
		Description: "List files in a directory",
		InputSchema: json.RawMessage(schema),
	}
}

type fileQuery struct {
	path string
	err  error
}

func (l FileList) Execute(cmd json.RawMessage) (harness.ToolResult, error) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return harness.ToolResult{}, err
	}
	if args.Path == "" {
		return harness.ToolResult{}, errors.New("path is required")
	}

	files, err := (&fileQuery{path: args.Path}).
		requireDir().
		execute()
	if err != nil {
		return harness.ToolResult{}, err
	}

	result, _ := json.Marshal(map[string]any{"files": files})
	return harness.ToolResult{Content: string(result)}, nil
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
