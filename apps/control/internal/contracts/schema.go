package contracts

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// ValidateSchema validates a complete message against the canonical shared JSON Schema.
// schemaRoot must point to packages/contracts/jsonschema in the repository.
func ValidateSchema(schemaRoot, schemaName string, raw []byte) error {
	root, err := filepath.Abs(schemaRoot)
	if err != nil { return fmt.Errorf("resolve schema root: %w", err) }

	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	commonPath := filepath.Join(root, "common-envelope.v1.schema.json")
	if err := addJSONResource(compiler, "https://ai-creative-studio.local/contracts/common-envelope.v1.schema.json", commonPath); err != nil {
		return fmt.Errorf("register common envelope schema: %w", err)
	}
	schemaPath := filepath.Join(root, schemaName)
	if err := addJSONResource(compiler, "https://ai-creative-studio.local/contracts/"+schemaName, schemaPath); err != nil {
		return fmt.Errorf("register schema: %w", err)
	}
	schema, err := compiler.Compile("https://ai-creative-studio.local/contracts/"+schemaName)
	if err != nil { return fmt.Errorf("compile schema: %w", err) }
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil { return fmt.Errorf("decode message JSON: %w", err) }
	if err := schema.Validate(value); err != nil { return fmt.Errorf("schema validation: %w", err) }
	return nil
}

func addJSONResource(compiler *jsonschema.Compiler, url, path string) error {
	file, err := os.Open(path)
	if err != nil { return err }
	defer file.Close()
	doc, err := jsonschema.UnmarshalJSON(file)
	if err != nil { return err }
	return compiler.AddResource(url, doc)
}
