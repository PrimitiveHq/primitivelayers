// Deprecated: This package is not actively used. It depends on jsonschema (v5)
// which is not part of the current architecture. See internal/compose/ for the
// active validation logic.
package schema

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v5"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

// Validator validates data against JSON Schemas derived from primitive definitions.
type Validator struct{}

// NewValidator creates a new schema validator.
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateConfig checks that a config map satisfies the primitive's input schema.
func (v *Validator) ValidateConfig(primitive *model.Primitive, config map[string]interface{}) ([]model.ValidationError, error) {
	jsonSchemaDoc := inputSchemaToJSONSchema(primitive)
	return v.validate(jsonSchemaDoc, config)
}

func (v *Validator) validate(schema map[string]interface{}, data map[string]interface{}) ([]model.ValidationError, error) {
	schemaBytes, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("marshal schema: %w", err)
	}

	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("schema.json", bytes.NewReader(schemaBytes)); err != nil {
		return nil, fmt.Errorf("add schema resource: %w", err)
	}

	sch, err := compiler.Compile("schema.json")
	if err != nil {
		return nil, fmt.Errorf("compile schema: %w", err)
	}

	if err := sch.Validate(data); err != nil {
		ve, ok := err.(*jsonschema.ValidationError)
		if !ok {
			return nil, fmt.Errorf("validate: %w", err)
		}

		var errs []model.ValidationError
		for _, detail := range ve.BasicOutput().Errors {
			errs = append(errs, model.ValidationError{
				Code:    "SCHEMA_VALIDATION",
				Path:    detail.InstanceLocation,
				Message: detail.Error,
			})
		}
		// Filter out the root wrapper error if we have leaf errors
		if len(errs) > 1 {
			errs = errs[1:]
		}
		return errs, nil
	}

	return nil, nil
}

// inputSchemaToJSONSchema converts a primitive's InputSchema to a standard JSON Schema document.
func inputSchemaToJSONSchema(p *model.Primitive) map[string]interface{} {
	properties := make(map[string]interface{})
	for name, prop := range p.Input.Properties {
		propDef := map[string]interface{}{
			"type": prop.Type,
		}
		if prop.Description != "" {
			propDef["description"] = prop.Description
		}
		if len(prop.Enum) > 0 {
			enumVals := make([]interface{}, len(prop.Enum))
			for i, e := range prop.Enum {
				enumVals[i] = e
			}
			propDef["enum"] = enumVals
		}
		if prop.Minimum != nil {
			propDef["minimum"] = *prop.Minimum
		}
		if prop.Maximum != nil {
			propDef["maximum"] = *prop.Maximum
		}
		properties[name] = propDef
	}

	schema := map[string]interface{}{
		"type":       "object",
		"properties": properties,
	}
	if len(p.Input.Required) > 0 {
		schema["required"] = p.Input.Required
	}
	return schema
}
