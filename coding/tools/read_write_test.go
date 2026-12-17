package tools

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

func TestWriteFile_Name(t *testing.T) {

	w := newWriteFileTool()

	name := w.Name()

	assert.Equal(t, "write_file", name)
}

func TestWriteFile_Description_Name(t *testing.T) {

	w := newWriteFileTool()

	desc := w.Description()

	assert.Equal(t, "write_file", desc.Name)
}

func TestWriteFile_Description_Description(t *testing.T) {

	w := newWriteFileTool()

	desc := w.Description()

	assert.Equal(t, "Write content to a file", desc.Description)
}

func TestWriteFile_Description_InputSchemaNotNil(t *testing.T) {

	w := newWriteFileTool()

	desc := w.Description()

	assert.NotNil(t, desc.InputSchema)
}

func TestWriteFile_Description_InputSchemaValidJSON(t *testing.T) {

	w := newWriteFileTool()

	desc := w.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
}

func TestWriteFile_Description_InputSchemaHasRequiredPath(t *testing.T) {

	w := newWriteFileTool()

	desc := w.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	pathProp := props["path"].(map[string]any)
	assert.Equal(t, "string", pathProp["type"])
}

func TestWriteFile_Description_InputSchemaHasRequiredContent(t *testing.T) {

	w := newWriteFileTool()

	desc := w.Description()

	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	contentProp := props["content"].(map[string]any)
	assert.Equal(t, "string", contentProp["type"])
}

func TestWriteFile_Execute_EmptyPathReturnsError(t *testing.T) {

	w := newWriteFileTool()

	res, err := w.Execute(json.RawMessage(`{"content": "test"}`))

	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestWriteFile_Execute_InvalidJSONReturnsError(t *testing.T) {

	w := newWriteFileTool()

	_, err := w.Execute(json.RawMessage(`{invalid`))

	require.Error(t, err)
}

func TestWriteFile_Execute_MissingContentReturnsError(t *testing.T) {

	w := newWriteFileTool()

	_, err := w.Execute(json.RawMessage(`{"path": "test.txt"}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "content")
}

func TestWriteFile_Execute_WrongTypeForPathReturnsError(t *testing.T) {

	w := newWriteFileTool()

	_, err := w.Execute(json.RawMessage(`{"path": 123, "content": "test"}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "path")
	assert.Contains(t, err.Error(), "string")
}

func TestWriteFile_Execute_WrongTypeForContentReturnsError(t *testing.T) {

	w := newWriteFileTool()

	_, err := w.Execute(json.RawMessage(`{"path": "test.txt", "content": 123}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "content")
	assert.Contains(t, err.Error(), "string")
}

func TestWriteFile_Execute_UnknownFieldReturnsError(t *testing.T) {

	w := newWriteFileTool()

	_, err := w.Execute(json.RawMessage(`{"path": "test.txt", "content": "test", "unknown": true}`))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown")
}

func TestWriteFile_Execute_WritesContent(t *testing.T) {

	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "output.txt")
	writeContent := "written content"

	w := newWriteFileTool()
	cmd := json.RawMessage(`{"path": "` + filePath + `", "content": "` + writeContent + `"}`)

	res, err := w.Execute(cmd)

	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	assert.True(t, out["success"].(bool))
	assert.Equal(t, filePath, out["path"].(string))

	readContent, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, writeContent, string(readContent))
}

func TestWriteFile_Execute_OverwritesExisting(t *testing.T) {

	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "existing.txt")
	require.NoError(t, os.WriteFile(filePath, []byte("old"), 0o644))

	w := newWriteFileTool()
	cmd := json.RawMessage(`{"path": "` + filePath + `", "content": "new"}`)

	res, err := w.Execute(cmd)

	require.NoError(t, err)

	readContent, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, "new", string(readContent))
	assert.NotEmpty(t, res.Content)
}

func TestWriteFile_Execute_NonExistentDirReturnsError(t *testing.T) {

	w := newWriteFileTool()
	cmd := json.RawMessage(`{"path": "/nonexistent/dir/file.txt", "content": "test"}`)

	res, err := w.Execute(cmd)

	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func newReadFileTool() ReadFile {
	return NewReadFile()
}

func newWriteFileTool() WriteFile {
	return NewWriteFile()
}
