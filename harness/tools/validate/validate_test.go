package validate

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateArgs_ValidArgs(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"path": {"type": "string"}
		},
		"required": ["path"],
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{"path": "test.txt"}`)

	err := ValidateArgs(schema, args)

	require.NoError(t, err)
}

func TestValidateArgs_MissingRequiredField(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"path": {"type": "string"}
		},
		"required": ["path"],
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "path")
}

func TestValidateArgs_WrongType(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"path": {"type": "string"}
		},
		"required": ["path"],
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{"path": 123}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "path")
	assert.Contains(t, err.Error(), "string")
}

func TestValidateArgs_UnknownField(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"path": {"type": "string"}
		},
		"required": ["path"],
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{"path": "test.txt", "unknown": true}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown")
}

func TestValidateArgs_InvalidJSON(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"path": {"type": "string"}
		},
		"required": ["path"],
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{invalid`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid arguments")
}

func TestValidateArgs_InvalidSchema(t *testing.T) {
	schema := json.RawMessage(`{invalid schema}`)
	args := json.RawMessage(`{"path": "test.txt"}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid tool schema")
}

func TestValidateArgs_BooleanField(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"verbose": {"type": "boolean"}
		},
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{"verbose": true}`)

	err := ValidateArgs(schema, args)

	require.NoError(t, err)
}

func TestValidateArgs_WrongTypeForBoolean(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"verbose": {"type": "boolean"}
		},
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{"verbose": "true"}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "verbose")
	assert.Contains(t, err.Error(), "boolean")
}

func TestValidateArgs_StringFieldWrongType(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"timeout": {"type": "string"}
		},
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{"timeout": 30}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "timeout")
	assert.Contains(t, err.Error(), "string")
}

func TestValidateArgs_EmptyObjectWithNoRequired(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"package": {"type": "string"}
		},
		"additionalProperties": false
	}`)
	args := json.RawMessage(`{}`)

	err := ValidateArgs(schema, args)

	require.NoError(t, err)
}

func TestValidateArgs_InvalidSchemaKeyword(t *testing.T) {
	schema := json.RawMessage(`{"type": 123}`)
	args := json.RawMessage(`{"path": "test.txt"}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid tool schema")
}

func TestValidateArgs_ArgsInvalidJSON(t *testing.T) {
	schema := json.RawMessage(`{"type": "object", "properties": {"path": {"type": "string"}}, "additionalProperties": false}`)
	args := json.RawMessage(`{invalid`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid arguments")
}

func TestValidateArgs_SchemaCompileError(t *testing.T) {
	schema := json.RawMessage(`{"type": "object", "properties": {"path": {"type": "invalid-type"}}, "additionalProperties": false}`)
	args := json.RawMessage(`{"path": "test.txt"}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid tool schema")
}

func TestValidateArgs_ValidationError(t *testing.T) {
	schema := json.RawMessage(`{"type": "object", "properties": {"path": {"type": "string", "minLength": 5}}, "additionalProperties": false}`)
	args := json.RawMessage(`{"path": "ab"}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid tool arguments")
}

func TestValidateArgs_AddResourceError(t *testing.T) {
	schema := json.RawMessage(`{"type": "object", "properties": {"path": {"type": "string"}}, "additionalProperties": false, "$ref": "#/definitions/missing"}`)
	args := json.RawMessage(`{"path": "test.txt"}`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid tool schema")
}

func TestValidateArgs_ArgsUnmarshalError(t *testing.T) {
	schema := json.RawMessage(`{"type": "object", "properties": {"path": {"type": "string"}}, "additionalProperties": false}`)
	args := json.RawMessage(`not-json`)

	err := ValidateArgs(schema, args)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid arguments")
}
