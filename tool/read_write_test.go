package tool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadFile_Name(t *testing.T) {
	// Arrange
	r := newReadFile()

	// Act
	name := r.Name()

	// Assert
	assert.Equal(t, "read_file", name)
}

func TestReadFile_Description_Name(t *testing.T) {
	// Arrange
	r := newReadFile()

	// Act
	desc := r.Description()

	// Assert
	assert.Equal(t, "read_file", desc.Name)
}

func TestReadFile_Description_Description(t *testing.T) {
	// Arrange
	r := newReadFile()

	// Act
	desc := r.Description()

	// Assert
	assert.Equal(t, "Read contents of a file", desc.Description)
}

func TestReadFile_Description_InputSchemaNotNil(t *testing.T) {
	// Arrange
	r := newReadFile()

	// Act
	desc := r.Description()

	// Assert
	assert.NotNil(t, desc.InputSchema)
}

func TestReadFile_Description_InputSchemaValidJSON(t *testing.T) {
	// Arrange
	r := newReadFile()

	// Act
	desc := r.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
}

func TestReadFile_Description_InputSchemaHasRequiredPath(t *testing.T) {
	// Arrange
	r := newReadFile()

	// Act
	desc := r.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	pathProp := props["path"].(map[string]any)
	assert.Equal(t, "string", pathProp["type"])
}

func TestReadFile_Execute_EmptyPathReturnsError(t *testing.T) {
	// Arrange
	r := newReadFile()

	// Act
	res, err := r.Execute(json.RawMessage(`{}`))

	// Assert
	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestReadFile_Execute_InvalidJSONReturnsError(t *testing.T) {
	// Arrange
	r := newReadFile()

	// Act
	_, err := r.Execute(json.RawMessage(`{invalid`))

	// Assert
	require.Error(t, err)
}

func TestReadFile_Execute_NonExistentPathReturnsError(t *testing.T) {
	// Arrange
	r := newReadFile()
	cmd := json.RawMessage(`{"path": "/nonexistent/file.txt"}`)

	// Act
	res, err := r.Execute(cmd)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestReadFile_Execute_ReadsContent(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.txt")
	expectedContent := "hello world\nline 2"
	require.NoError(t, os.WriteFile(filePath, []byte(expectedContent), 0o644))

	r := newReadFile()
	cmd := json.RawMessage(`{"path": "` + filePath + `"}`)

	// Act
	res, err := r.Execute(cmd)

	// Assert
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content), &out))
	content := out["content"].(string)
	assert.Equal(t, expectedContent, content)
}

func TestWriteFile_Name(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	name := w.Name()

	// Assert
	assert.Equal(t, "write_file", name)
}

func TestWriteFile_Description_Name(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	desc := w.Description()

	// Assert
	assert.Equal(t, "write_file", desc.Name)
}

func TestWriteFile_Description_Description(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	desc := w.Description()

	// Assert
	assert.Equal(t, "Write content to a file", desc.Description)
}

func TestWriteFile_Description_InputSchemaNotNil(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	desc := w.Description()

	// Assert
	assert.NotNil(t, desc.InputSchema)
}

func TestWriteFile_Description_InputSchemaValidJSON(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	desc := w.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
}

func TestWriteFile_Description_InputSchemaHasRequiredPath(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	desc := w.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	pathProp := props["path"].(map[string]any)
	assert.Equal(t, "string", pathProp["type"])
}

func TestWriteFile_Description_InputSchemaHasRequiredContent(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	desc := w.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	contentProp := props["content"].(map[string]any)
	assert.Equal(t, "string", contentProp["type"])
}

func TestWriteFile_Execute_EmptyPathReturnsError(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	res, err := w.Execute(json.RawMessage(`{"content": "test"}`))

	// Assert
	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestWriteFile_Execute_InvalidJSONReturnsError(t *testing.T) {
	// Arrange
	w := newWriteFile()

	// Act
	_, err := w.Execute(json.RawMessage(`{invalid`))

	// Assert
	require.Error(t, err)
}

func TestWriteFile_Execute_WritesContent(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "output.txt")
	writeContent := "written content"

	w := newWriteFile()
	cmd := json.RawMessage(`{"path": "` + filePath + `", "content": "` + writeContent + `"}`)

	// Act
	res, err := w.Execute(cmd)

	// Assert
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
	// Arrange
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "existing.txt")
	require.NoError(t, os.WriteFile(filePath, []byte("old"), 0o644))

	w := newWriteFile()
	cmd := json.RawMessage(`{"path": "` + filePath + `", "content": "new"}`)

	// Act
	res, err := w.Execute(cmd)

	// Assert
	require.NoError(t, err)

	readContent, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, "new", string(readContent))
	assert.NotEmpty(t, res.Content)
}

func TestWriteFile_Execute_NonExistentDirReturnsError(t *testing.T) {
	// Arrange
	w := newWriteFile()
	cmd := json.RawMessage(`{"path": "/nonexistent/dir/file.txt", "content": "test"}`)

	// Act
	res, err := w.Execute(cmd)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func newReadFile() ReadFile {
	return NewReadFile()
}

func newWriteFile() WriteFile {
	return NewWriteFile()
}
