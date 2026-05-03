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
