// Deprecated: This package is not actively used. See internal/compose/ for the
// active validation logic.
package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

func TestValidateConfig_Valid(t *testing.T) {
	v := NewValidator()
	prim := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"title": {Type: "string"},
				"value": {Type: "number"},
			},
			Required: []string{"title"},
		},
	}

	errs, err := v.ValidateConfig(prim, map[string]interface{}{
		"title": "Revenue",
		"value": float64(42),
	})
	require.NoError(t, err)
	assert.Empty(t, errs)
}

func TestValidateConfig_MissingRequired(t *testing.T) {
	v := NewValidator()
	prim := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"title": {Type: "string"},
			},
			Required: []string{"title"},
		},
	}

	errs, err := v.ValidateConfig(prim, map[string]interface{}{})
	require.NoError(t, err)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "SCHEMA_VALIDATION", errs[0].Code)
}

func TestValidateConfig_WrongType(t *testing.T) {
	v := NewValidator()
	prim := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"count": {Type: "integer"},
			},
		},
	}

	errs, err := v.ValidateConfig(prim, map[string]interface{}{
		"count": "not-a-number",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, errs)
}

func TestValidateConfig_EmptySchema(t *testing.T) {
	v := NewValidator()
	prim := &model.Primitive{
		Input: model.InputSchema{},
	}

	errs, err := v.ValidateConfig(prim, map[string]interface{}{
		"anything": "goes",
	})
	require.NoError(t, err)
	assert.Empty(t, errs)
}
