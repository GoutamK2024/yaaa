package read_file

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadFile_Name(t *testing.T) {

	r := newReadFileTool()

	name := r.Name()

	assert.Equal(t, "read_file", name)
}

func TestReadFile_Description_Name(t *testing.T) {

	r := newReadFileTool()

	desc := r.Description()

	assert.Equal(t, "read_file", desc.Name)
}

func TestReadFile_Description_Description(t *testing.T) {

	r := newReadFileTool()

	desc := r.Description()

	assert.Equal(t, "Read contents of a file", desc.Description)
}

func TestReadFile_Description_InputSchemaNotNil(t *testing.T) {

	r := newReadFileTool()

	desc := r.Description()

	assert.NotNil(t, desc.InputSchema)
}

func TestReadFile_Description_InputSchemaValidJSON(t *testing.T) {

	r := newReadFileTool()

	desc := r.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
}

func TestReadFile_Description_InputSchemaHasRequiredPath(t *testing.T) {

	r := newReadFileTool()

	desc := r.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	pathProp := props["path"].(map[string]any)
	assert.Equal(t, "string", pathProp["type"])
}

func TestReadFile_Execute_EmptyPathReturnsError(t *testing.T) {

	r := newReadFileTool()

	res, err := r.Execute(json.RawMessage(`{}`))

	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestReadFile_Execute_InvalidJSONReturnsError(t *testing.T) {

	r := newReadFileTool()

	_, err := r.Execute(json.RawMessage(`{invalid`))

	require.Error(t, err)
}

func TestReadFile_Execute_WrongTypeForPathReturnsError(t *testing.T) {

	r := newReadFileTool()

	_, err := r.Execute(json.RawMessage(`{"path": 123}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "path")
	assert.Contains(t, err.Error(), "string")
}

func TestReadFile_Execute_UnknownFieldReturnsError(t *testing.T) {

	r := newReadFileTool()

	_, err := r.Execute(json.RawMessage(`{"path": "test.txt", "unknown": true}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown")
}

func TestReadFile_Execute_NonExistentPathReturnsError(t *testing.T) {

	r := newReadFileTool()
	cmd := json.RawMessage(`{"path": "/nonexistent/file.txt"}`)

	res, err := r.Execute(cmd)

	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestReadFile_Execute_ReadsContent(t *testing.T) {

	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.txt")
	expectedContent := "hello world\nline 2"
	require.NoError(t, os.WriteFile(filePath, []byte(expectedContent), 0o644))

	r := newReadFileTool()
	cmd := json.RawMessage(`{"path": "` + filePath + `"}`)

	res, err := r.Execute(cmd)

	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	content := out["content"].(string)
	assert.Equal(t, expectedContent, content)
}

func TestReadFile_Execute_ReadDirError(t *testing.T) {
	r := newReadFileTool()

	tmpDir := t.TempDir()
	_, err := r.Execute(json.RawMessage(`{"path": "` + tmpDir + `"}`))

	require.Error(t, err)
}

func TestReadFile_Execute_JSONUnmarshalError(t *testing.T) {
	r := newReadFileTool()

	_, err := r.Execute(json.RawMessage(`not-json`))

	require.Error(t, err)
}

func TestReadFile_Execute_ValidJSONButUnmarshalFails(t *testing.T) {
	r := newReadFileTool()

	_, err := r.Execute(json.RawMessage(`{"path": {"nested": "object"}}`))

	require.Error(t, err)
}

func TestReadFile_Execute_ReadFileError(t *testing.T) {
	r := newReadFileTool()

	tmpDir := t.TempDir()
	_, err := r.Execute(json.RawMessage(`{"path": "` + tmpDir + `"}`))

	require.Error(t, err)
}

func newReadFileTool() ReadFile {
	return NewReadFile()
}
