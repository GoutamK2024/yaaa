package validate

import (
	"encoding/json"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// ValidateArgs validates tool arguments against a JSON schema.
func ValidateArgs(schema json.RawMessage, args json.RawMessage) error {
	var schemaDoc map[string]any
	if err := json.Unmarshal(schema, &schemaDoc); err != nil {
		return fmt.Errorf("invalid tool schema: %w", err)
	}

	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()

	if err := compiler.AddResource("tool-schema.json", schemaDoc); err != nil {
		return fmt.Errorf("invalid tool schema: %w", err)
	}

	schemaReader, err := compiler.Compile("tool-schema.json")
	if err != nil {
		return fmt.Errorf("invalid tool schema: %w", err)
	}

	var argsObj map[string]any
	if err := json.Unmarshal(args, &argsObj); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}

	if err := schemaReader.Validate(argsObj); err != nil {
		return fmt.Errorf("invalid tool arguments: %w", err)
	}

	return nil
}
