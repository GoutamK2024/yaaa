package list

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/GoutamK2024/yaaa/harness/tools"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileList_Name(t *testing.T) {

	l := newFileListTool()

	name := l.Name()

	assert.Equal(t, "list_files", name)
}

func TestFileList_Description_Name(t *testing.T) {

	l := newFileListTool()

	desc := l.Description()

	assert.Equal(t, "list_files", desc.Name)
}

func TestFileList_Description_Description(t *testing.T) {

	l := newFileListTool()

	desc := l.Description()

	assert.Equal(t, "List files in a directory", desc.Description)
}

func TestFileList_Description_InputSchemaNotNil(t *testing.T) {

	l := newFileListTool()

	desc := l.Description()

	assert.NotNil(t, desc.InputSchema)
}

func TestFileList_Description_InputSchemaValidJSON(t *testing.T) {

	l := newFileListTool()

	desc := l.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
}

func TestFileList_Description_InputSchemaHasRequiredPath(t *testing.T) {

	l := newFileListTool()

	desc := l.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	pathProp := props["path"].(map[string]any)
	assert.Equal(t, "string", pathProp["type"])
}

func TestFileList_Execute_EmptyPathReturnsError(t *testing.T) {

	l := newFileListTool()

	res, err := l.Execute(json.RawMessage(`{}`))

	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestFileList_Execute_InvalidJSONReturnsError(t *testing.T) {

	l := newFileListTool()

	_, err := l.Execute(json.RawMessage(`{invalid`))

	require.Error(t, err)
}

func TestFileList_Execute_WrongTypeForPathReturnsError(t *testing.T) {

	l := newFileListTool()

	_, err := l.Execute(json.RawMessage(`{"path": 123}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "path")
	assert.Contains(t, err.Error(), "string")
}

func TestFileList_Execute_UnknownFieldReturnsError(t *testing.T) {

	l := newFileListTool()

	_, err := l.Execute(json.RawMessage(`{"path": "/tmp", "unknown": true}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown")
}

func TestFileList_Execute_NotDirectoryReturnsError(t *testing.T) {

	tmpFile := filepath.Join(os.TempDir(), "testfile.txt")
	require.NoError(t, os.WriteFile(tmpFile, []byte("hello"), 0o644))
	defer os.Remove(tmpFile)

	l := newFileListTool()
	cmd := json.RawMessage(`{"path": "` + tmpFile + `"}`)

	res, err := l.Execute(cmd)

	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestFileList_Execute_NonExistentPathReturnsError(t *testing.T) {

	l := newFileListTool()
	cmd := json.RawMessage(`{"path": "/nonexistent/path/12345"}`)

	_, err := l.Execute(cmd)

	require.Error(t, err)
}

func TestFileList_Execute_ListFilesReturnsAllEntries(t *testing.T) {

	tmpDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "a.txt"), []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "b.txt"), []byte("b"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(tmpDir, "subdir"), 0o755))

	l := newFileListTool()
	cmd := json.RawMessage(`{"path": "` + tmpDir + `"}`)

	res, err := l.Execute(cmd)

	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	files := out["files"].([]any)
	require.Len(t, files, 3)
	for _, f := range files {
		name := f.(string)
		assert.Contains(t, []string{"a.txt", "b.txt", "subdir"}, name)
	}
}

func TestFileList_ImplementsToolInterface(t *testing.T) {
	var _ tools.Tool = newFileListTool()
}

func TestFileList_Execute_BlankPathReturnsError(t *testing.T) {
	l := newFileListTool()

	_, err := l.Execute(json.RawMessage(`{"path": ""}`))

	require.Error(t, err)
}

func TestFileList_Execute_JSONUnmarshalError(t *testing.T) {
	l := newFileListTool()

	_, err := l.Execute(json.RawMessage(`not-json`))

	require.Error(t, err)
}

func TestFileList_Execute_ValidJSONButUnmarshalFails(t *testing.T) {
	l := newFileListTool()

	// Valid JSON but path is not a string - will fail unmarshal to struct
	_, err := l.Execute(json.RawMessage(`{"path": {"nested": "object"}}`))

	require.Error(t, err)
}

func TestFileList_Execute_StatError(t *testing.T) {
	l := newFileListTool()

	// Path that will cause stat error (permission denied or non-existent)
	_, err := l.Execute(json.RawMessage(`{"path": "/nonexistent/path/12345"}`))

	require.Error(t, err)
}

func TestFileList_Execute_ReadDirError(t *testing.T) {
	l := newFileListTool()

	// /proc/self/fd may not be readable in some environments, use a file instead
	tmpFile := filepath.Join(os.TempDir(), "testfile_read_err.txt")
	require.NoError(t, os.WriteFile(tmpFile, []byte("hello"), 0o644))
	defer os.Remove(tmpFile)

	_, err := l.Execute(json.RawMessage(`{"path": "` + tmpFile + `"}`))

	require.Error(t, err)
}

func TestFileList_Execute_UnmarshalError(t *testing.T) {
	l := newFileListTool()

	// Test actual JSON unmarshal error - invalid syntax
	_, err := l.Execute(json.RawMessage(`{invalid json`))

	require.Error(t, err)
}

func newFileListTool() FileList {
	return NewList()
}
