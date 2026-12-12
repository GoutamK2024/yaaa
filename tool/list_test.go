package tool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	toolpkg "ai_agent/harness/tools"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileList_Name(t *testing.T) {
	// Arrange
	l := newFileList()

	// Act
	name := l.Name()

	// Assert
	assert.Equal(t, "list_files", name)
}

func TestFileList_Description_Name(t *testing.T) {
	// Arrange
	l := newFileList()

	// Act
	desc := l.Description()

	// Assert
	assert.Equal(t, "list_files", desc.Name)
}

func TestFileList_Description_Description(t *testing.T) {
	// Arrange
	l := newFileList()

	// Act
	desc := l.Description()

	// Assert
	assert.Equal(t, "List files in a directory", desc.Description)
}

func TestFileList_Description_InputSchemaNotNil(t *testing.T) {
	// Arrange
	l := newFileList()

	// Act
	desc := l.Description()

	// Assert
	assert.NotNil(t, desc.InputSchema)
}

func TestFileList_Description_InputSchemaValidJSON(t *testing.T) {
	// Arrange
	l := newFileList()

	// Act
	desc := l.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
}

func TestFileList_Description_InputSchemaHasRequiredPath(t *testing.T) {
	// Arrange
	l := newFileList()

	// Act
	desc := l.Description()

	// Assert
	var schema map[string]any
	require.NoError(t, json.Unmarshal(desc.InputSchema, &schema))
	props := schema["properties"].(map[string]any)
	pathProp := props["path"].(map[string]any)
	assert.Equal(t, "string", pathProp["type"])
}

func TestFileList_Execute_EmptyPathReturnsError(t *testing.T) {
	// Arrange
	l := newFileList()

	// Act
	res, err := l.Execute(json.RawMessage(`{}`))

	// Assert
	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestFileList_Execute_InvalidJSONReturnsError(t *testing.T) {
	// Arrange
	l := newFileList()

	// Act
	_, err := l.Execute(json.RawMessage(`{invalid`))

	// Assert
	require.Error(t, err)
}

func TestFileList_Execute_NotDirectoryReturnsError(t *testing.T) {
	// Arrange
	tmpFile := filepath.Join(os.TempDir(), "testfile.txt")
	require.NoError(t, os.WriteFile(tmpFile, []byte("hello"), 0o644))
	defer os.Remove(tmpFile)

	l := newFileList()
	cmd := json.RawMessage(`{"path": "` + tmpFile + `"}`)

	// Act
	res, err := l.Execute(cmd)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res.Content)
}

func TestFileList_Execute_NonExistentPathReturnsError(t *testing.T) {
	// Arrange
	l := newFileList()
	cmd := json.RawMessage(`{"path": "/nonexistent/path/12345"}`)

	// Act
	_, err := l.Execute(cmd)

	// Assert
	require.Error(t, err)
}

func TestFileList_Execute_ListFilesReturnsAllEntries(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "a.txt"), []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "b.txt"), []byte("b"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(tmpDir, "subdir"), 0o755))

	l := newFileList()
	cmd := json.RawMessage(`{"path": "` + tmpDir + `"}`)

	// Act
	res, err := l.Execute(cmd)

	// Assert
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
	var _ toolpkg.Tool = newFileList()
}

func newFileList() FileList {
	return NewList()
}
