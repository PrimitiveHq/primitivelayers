package tokens

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImportW3C(t *testing.T) {
	w3cJSON := `{
		"color": {
			"primary": {
				"$value": "#ff0000",
				"$type": "color",
				"$description": "Primary brand color"
			},
			"secondary": {
				"$value": "#00ff00",
				"$type": "color"
			}
		},
		"spacing": {
			"small": {
				"$value": "4px",
				"$type": "dimension"
			}
		}
	}`

	result, err := ImportW3C([]byte(w3cJSON))
	require.NoError(t, err)
	assert.Equal(t, 3, result.Imported)
	assert.Equal(t, "w3c", result.TokenSet.Source)

	// Check token types
	colorCount := 0
	spacingCount := 0
	for _, tok := range result.TokenSet.Tokens {
		switch tok.Type {
		case TokenColor:
			colorCount++
		case TokenSpacing:
			spacingCount++
		}
	}
	assert.Equal(t, 2, colorCount)
	assert.Equal(t, 1, spacingCount)
}

func TestImportStyleDictionary(t *testing.T) {
	sdJSON := `{
		"color": {
			"brand": {
				"value": "#ff0000",
				"category": "color",
				"comment": "Brand color"
			}
		},
		"size": {
			"base": {
				"value": "16px",
				"category": "size"
			}
		}
	}`

	result, err := ImportStyleDictionary([]byte(sdJSON))
	require.NoError(t, err)
	assert.Equal(t, 2, result.Imported)
	assert.Equal(t, "style-dictionary", result.TokenSet.Source)
}

func TestImportFigma(t *testing.T) {
	figmaJSON := `{
		"variables": [
			{
				"name": "primary-color",
				"type": "COLOR",
				"value": "#ff0000",
				"description": "Primary color",
				"group": "colors"
			}
		]
	}`

	result, err := ImportFigma([]byte(figmaJSON))
	require.NoError(t, err)
	assert.Equal(t, 1, result.Imported)
	assert.Equal(t, "figma", result.TokenSet.Source)
	assert.Equal(t, TokenColor, result.TokenSet.Tokens[0].Type)
}

func TestImportFigma_FlatFormat(t *testing.T) {
	figmaJSON := `{
		"primary-color": "#ff0000",
		"spacing-small": "4px"
	}`

	result, err := ImportFigma([]byte(figmaJSON))
	require.NoError(t, err)
	assert.Equal(t, 2, result.Imported)
}

func TestGenerateConstraints(t *testing.T) {
	tokenSet := &TokenSet{
		Tokens: []*DesignToken{
			{Name: "red", Value: "#ff0000", Type: TokenColor},
			{Name: "blue", Value: "#0000ff", Type: TokenColor},
			{Name: "sm", Value: "4px", Type: TokenSpacing},
		},
	}

	constraints := GenerateConstraints(tokenSet)
	assert.Contains(t, constraints, "color")
	assert.Contains(t, constraints, "spacing")

	colorConstraint := constraints["color"].(map[string]interface{})
	assert.Len(t, colorConstraint["enum"], 2)
}

func TestDetectDrift(t *testing.T) {
	baseline := &TokenSet{
		Tokens: []*DesignToken{
			{Name: "red", Value: "#ff0000", Type: TokenColor},
			{Name: "blue", Value: "#0000ff", Type: TokenColor},
			{Name: "old-token", Value: "value", Type: TokenOther},
		},
	}

	current := &TokenSet{
		Tokens: []*DesignToken{
			{Name: "red", Value: "#ff0000", Type: TokenColor},
			{Name: "blue", Value: "#0000ee", Type: TokenColor},
			{Name: "new-token", Value: "value", Type: TokenOther},
		},
	}

	drift := DetectDrift(baseline, current)
	assert.True(t, drift.HasDrift)
	assert.Contains(t, drift.Added, "new-token")
	assert.Contains(t, drift.Removed, "old-token")
	assert.Contains(t, drift.Modified, "blue")
}

func TestValidateTokens(t *testing.T) {
	tokenSet := &TokenSet{
		Tokens: []*DesignToken{
			{Name: "", Value: "#ff0000"},
			{Name: "valid", Value: nil},
			{Name: "dup", Value: "a"},
			{Name: "dup", Value: "b"},
		},
	}

	errors := ValidateTokens(tokenSet)
	assert.Len(t, errors, 3)
}

func TestImportW3C_Invalid(t *testing.T) {
	_, err := ImportW3C([]byte(`invalid`))
	assert.Error(t, err)
}

func TestInferTypeFromName(t *testing.T) {
	tests := []struct {
		name     string
		expected TokenType
	}{
		{"primary-color", TokenColor},
		{"spacing-small", TokenSpacing},
		{"font-size", TokenTypography},
		{"border-width", TokenBorder},
		{"box-shadow", TokenShadow},
		{"icon-opacity", TokenOpacity},
		{"container-width", TokenSizing},
		{"random-prop", TokenOther},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, inferTypeFromName(tt.name))
		})
	}
}

func TestSerialization(t *testing.T) {
	token := &DesignToken{
		Name:  "primary",
		Value: "#ff0000",
		Type:  TokenColor,
	}

	data, err := json.Marshal(token)
	require.NoError(t, err)

	var loaded DesignToken
	err = json.Unmarshal(data, &loaded)
	require.NoError(t, err)
	assert.Equal(t, token.Name, loaded.Name)
}

// --- Additional tests for mapW3CType ---

func TestMapW3CType_AllKnownTypes(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"color", TokenColor},
		{"Color", TokenColor},
		{"COLOR", TokenColor},
		{"dimension", TokenSpacing},
		{"spacing", TokenSpacing},
		{"fontFamily", TokenTypography},
		{"fontWeight", TokenTypography},
		{"fontSize", TokenTypography},
		{"typography", TokenTypography},
		{"sizing", TokenSizing},
		{"size", TokenSizing},
		{"border", TokenBorder},
		{"borderWidth", TokenBorder},
		{"borderRadius", TokenBorder},
		{"shadow", TokenShadow},
		{"boxShadow", TokenShadow},
		{"opacity", TokenOpacity},
		{"duration", TokenDuration},
		{"transition", TokenDuration},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, mapW3CType(tt.input))
		})
	}
}

func TestMapW3CType_Unknown(t *testing.T) {
	assert.Equal(t, TokenOther, mapW3CType("cubicBezier"))
	assert.Equal(t, TokenOther, mapW3CType("number"))
	assert.Equal(t, TokenOther, mapW3CType("strokeStyle"))
	assert.Equal(t, TokenOther, mapW3CType("gradient"))
	assert.Equal(t, TokenOther, mapW3CType("unknown-type"))
}

func TestMapW3CType_EmptyString(t *testing.T) {
	assert.Equal(t, TokenOther, mapW3CType(""))
}

func TestMapW3CType_CaseInsensitive(t *testing.T) {
	assert.Equal(t, TokenColor, mapW3CType("COLOR"))
	assert.Equal(t, TokenColor, mapW3CType("cOlOr"))
	assert.Equal(t, TokenSpacing, mapW3CType("DIMENSION"))
	assert.Equal(t, TokenDuration, mapW3CType("DURATION"))
}

// --- Additional tests for mapSDCategory ---

func TestMapSDCategory_AllKnownCategories(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"color", TokenColor},
		{"background-color", TokenColor},
		{"text-color", TokenColor},
		{"size", TokenSpacing},
		{"spacing", TokenSpacing},
		{"font", TokenTypography},
		{"font-size", TokenTypography},
		{"font-weight", TokenTypography},
		{"font-family", TokenTypography},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, mapSDCategory(tt.input))
		})
	}
}

func TestMapSDCategory_Unknown(t *testing.T) {
	assert.Equal(t, TokenOther, mapSDCategory("border"))
	assert.Equal(t, TokenOther, mapSDCategory("unknown"))
	assert.Equal(t, TokenOther, mapSDCategory(""))
}

// --- Additional tests for mapFigmaType ---

func TestMapFigmaType_AllKnownTypes(t *testing.T) {
	tests := []struct {
		input    string
		expected TokenType
	}{
		{"COLOR", TokenColor},
		{"color", TokenColor},
		{"FLOAT", TokenSpacing},
		{"float", TokenSpacing},
		{"NUMBER", TokenSpacing},
		{"number", TokenSpacing},
		{"STRING", TokenOther},
		{"string", TokenOther},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, mapFigmaType(tt.input))
		})
	}
}

func TestMapFigmaType_Boolean(t *testing.T) {
	assert.Equal(t, TokenOther, mapFigmaType("BOOLEAN"))
	assert.Equal(t, TokenOther, mapFigmaType("boolean"))
}

func TestMapFigmaType_EmptyString(t *testing.T) {
	assert.Equal(t, TokenOther, mapFigmaType(""))
}

func TestImportW3C_EmptyObject(t *testing.T) {
	result, err := ImportW3C([]byte(`{}`))
	require.NoError(t, err)
	assert.Equal(t, 0, result.Imported)
}

func TestImportStyleDictionary_Invalid(t *testing.T) {
	_, err := ImportStyleDictionary([]byte(`not json`))
	assert.Error(t, err)
}

func TestImportFigma_Invalid(t *testing.T) {
	_, err := ImportFigma([]byte(`not json at all!!!`))
	assert.Error(t, err)
}
