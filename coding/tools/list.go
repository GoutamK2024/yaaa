package tools

import (
	"encoding/json"
	"errors"
	"os"

	toolpkg "ai_agent/harness/tools"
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

func (l FileList) Description() toolpkg.Descriptor {
	return toolpkg.Descriptor{
		Name:        l.Name(),
		Description: "List files in a directory",
		InputSchema: json.RawMessage(listFilesSchema),
	}
}

type fileQuery struct {
	path string
	err  error
}

func (l FileList) Execute(cmd json.RawMessage) (toolpkg.ToolResult, error) {
	if err := toolpkg.ValidateArgs(json.RawMessage(listFilesSchema), cmd); err != nil {
		return toolpkg.ToolResult{}, err
	}

	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(cmd, &args); err != nil {
		return toolpkg.ToolResult{}, err
	}
	if args.Path == "" {
		return toolpkg.ToolResult{}, errors.New("path is required")
	}

	files, err := (&fileQuery{path: args.Path}).
		requireDir().
		execute()
	if err != nil {
		return toolpkg.ToolResult{}, err
	}

	result, _ := json.Marshal(map[string]any{"files": files})
	return toolpkg.ToolResult{Content: string(result)}, nil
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
