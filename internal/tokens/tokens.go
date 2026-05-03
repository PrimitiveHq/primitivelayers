// Package tokens implements a design token bridge for importing tokens from
// W3C Design Token Community Group format, Style Dictionary JSON, and Figma
// Variables API export. Normalizes to internal DesignToken model and generates
// JSON Schema constraints from token values.
package tokens

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// TokenType categorizes design tokens.
type TokenType string

const (
	TokenColor      TokenType = "color"
	TokenSpacing    TokenType = "spacing"
	TokenTypography TokenType = "typography"
	TokenSizing     TokenType = "sizing"
	TokenBorder     TokenType = "border"
	TokenShadow     TokenType = "shadow"
	TokenOpacity    TokenType = "opacity"
	TokenDuration   TokenType = "duration"
	TokenOther      TokenType = "other"
)

// DesignToken is the normalized internal representation of a design token.
type DesignToken struct {
	Name        string      `json:"name"`
	Value       interface{} `json:"value"`
	Type        TokenType   `json:"type"`
	Description string      `json:"description,omitempty"`
	Group       string      `json:"group,omitempty"`
	Source      string      `json:"source,omitempty"`
	Aliases     []string    `json:"aliases,omitempty"`
}

// TokenSet is a collection of design tokens with metadata.
type TokenSet struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Tokens      []*DesignToken `json:"tokens"`
	ImportedAt  time.Time      `json:"imported_at"`
	Source      string         `json:"source"`
	Version     string         `json:"version,omitempty"`
}

// ImportResult contains the outcome of a token import operation.
type ImportResult struct {
	TokenSet   *TokenSet `json:"token_set"`
	Imported   int       `json:"imported"`
	Skipped    int       `json:"skipped"`
	Warnings   []string  `json:"warnings,omitempty"`
	Errors     []string  `json:"errors,omitempty"`
}

// DriftResult contains the outcome of comparing two token sets.
type DriftResult struct {
	Added    []string `json:"added,omitempty"`
	Removed  []string `json:"removed,omitempty"`
	Modified []string `json:"modified,omitempty"`
	HasDrift bool     `json:"has_drift"`
}

// ImportW3C imports tokens from W3C Design Token Community Group format.
func ImportW3C(data []byte) (*ImportResult, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid W3C token JSON: %w", err)
	}

	result := &ImportResult{
		TokenSet: &TokenSet{
			Name:       "w3c-import",
			ImportedAt: time.Now().UTC(),
			Source:     "w3c",
		},
	}

	parseW3CGroup(raw, "", result)
	return result, nil
}

func parseW3CGroup(group map[string]interface{}, prefix string, result *ImportResult) {
	for key, val := range group {
		if key == "$description" || key == "$type" {
			continue
		}

		obj, ok := val.(map[string]interface{})
		if !ok {
			continue
		}

		// If it has $value, it's a token
		if _, hasValue := obj["$value"]; hasValue {
			name := key
			if prefix != "" {
				name = prefix + "." + key
			}

			tokenType := TokenOther
			if t, ok := obj["$type"].(string); ok {
				tokenType = mapW3CType(t)
			}

			token := &DesignToken{
				Name:   name,
				Value:  obj["$value"],
				Type:   tokenType,
				Source: "w3c",
			}
			if desc, ok := obj["$description"].(string); ok {
				token.Description = desc
			}
			if prefix != "" {
				token.Group = prefix
			}

			result.TokenSet.Tokens = append(result.TokenSet.Tokens, token)
			result.Imported++
		} else {
			// It's a group
			newPrefix := key
			if prefix != "" {
				newPrefix = prefix + "." + key
			}
			parseW3CGroup(obj, newPrefix, result)
		}
	}
}

func mapW3CType(t string) TokenType {
	switch strings.ToLower(t) {
	case "color":
		return TokenColor
	case "dimension", "spacing":
		return TokenSpacing
	case "fontfamily", "fontweight", "fontsize", "typography":
		return TokenTypography
	case "sizing", "size":
		return TokenSizing
	case "border", "borderwidth", "borderradius":
		return TokenBorder
	case "shadow", "boxshadow":
		return TokenShadow
	case "opacity":
		return TokenOpacity
	case "duration", "transition":
		return TokenDuration
	default:
		return TokenOther
	}
}

// ImportStyleDictionary imports tokens from Style Dictionary JSON format.
func ImportStyleDictionary(data []byte) (*ImportResult, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid Style Dictionary JSON: %w", err)
	}

	result := &ImportResult{
		TokenSet: &TokenSet{
			Name:       "style-dictionary-import",
			ImportedAt: time.Now().UTC(),
			Source:     "style-dictionary",
		},
	}

	parseSDGroup(raw, "", result)
	return result, nil
}

func parseSDGroup(group map[string]interface{}, prefix string, result *ImportResult) {
	for key, val := range group {
		obj, ok := val.(map[string]interface{})
		if !ok {
			continue
		}

		if _, hasValue := obj["value"]; hasValue {
			name := key
			if prefix != "" {
				name = prefix + "-" + key
			}

			tokenType := TokenOther
			if cat, ok := obj["category"].(string); ok {
				tokenType = mapSDCategory(cat)
			} else if prefix != "" {
				tokenType = inferTypeFromName(prefix + "-" + key)
			}

			token := &DesignToken{
				Name:   name,
				Value:  obj["value"],
				Type:   tokenType,
				Source: "style-dictionary",
			}
			if desc, ok := obj["comment"].(string); ok {
				token.Description = desc
			}
			if prefix != "" {
				token.Group = prefix
			}

			result.TokenSet.Tokens = append(result.TokenSet.Tokens, token)
			result.Imported++
		} else {
			newPrefix := key
			if prefix != "" {
				newPrefix = prefix + "-" + key
			}
			parseSDGroup(obj, newPrefix, result)
		}
	}
}

func mapSDCategory(cat string) TokenType {
	switch strings.ToLower(cat) {
	case "color", "background-color", "text-color":
		return TokenColor
	case "size", "spacing":
		return TokenSpacing
	case "font", "font-size", "font-weight", "font-family":
		return TokenTypography
	default:
		return TokenOther
	}
}

func inferTypeFromName(name string) TokenType {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "color"):
		return TokenColor
	case strings.Contains(lower, "spacing") || strings.Contains(lower, "gap") || strings.Contains(lower, "margin") || strings.Contains(lower, "padding"):
		return TokenSpacing
	case strings.Contains(lower, "font") || strings.Contains(lower, "text") || strings.Contains(lower, "typography"):
		return TokenTypography
	case strings.Contains(lower, "border") || strings.Contains(lower, "radius"):
		return TokenBorder
	case strings.Contains(lower, "size") || strings.Contains(lower, "width") || strings.Contains(lower, "height"):
		return TokenSizing
	case strings.Contains(lower, "shadow"):
		return TokenShadow
	case strings.Contains(lower, "opacity"):
		return TokenOpacity
	default:
		return TokenOther
	}
}

// ImportFigma imports tokens from Figma Variables API export format.
func ImportFigma(data []byte) (*ImportResult, error) {
	var raw struct {
		Variables []struct {
			Name        string      `json:"name"`
			Type        string      `json:"type"`
			Value       interface{} `json:"value"`
			Description string      `json:"description"`
			Group       string      `json:"group"`
		} `json:"variables"`
	}

	if err := json.Unmarshal(data, &raw); err != nil || len(raw.Variables) == 0 {
		// Try flat format
		var flat map[string]interface{}
		if err2 := json.Unmarshal(data, &flat); err2 != nil {
			return nil, fmt.Errorf("invalid Figma token JSON: %w", err2)
		}
		return importFigmaFlat(flat)
	}

	result := &ImportResult{
		TokenSet: &TokenSet{
			Name:       "figma-import",
			ImportedAt: time.Now().UTC(),
			Source:     "figma",
		},
	}

	for _, v := range raw.Variables {
		tokenType := mapFigmaType(v.Type)
		token := &DesignToken{
			Name:        v.Name,
			Value:       v.Value,
			Type:        tokenType,
			Description: v.Description,
			Group:       v.Group,
			Source:      "figma",
		}
		result.TokenSet.Tokens = append(result.TokenSet.Tokens, token)
		result.Imported++
	}

	return result, nil
}

func importFigmaFlat(data map[string]interface{}) (*ImportResult, error) {
	result := &ImportResult{
		TokenSet: &TokenSet{
			Name:       "figma-import",
			ImportedAt: time.Now().UTC(),
			Source:     "figma",
		},
	}

	for key, val := range data {
		token := &DesignToken{
			Name:   key,
			Value:  val,
			Type:   inferTypeFromName(key),
			Source: "figma",
		}
		result.TokenSet.Tokens = append(result.TokenSet.Tokens, token)
		result.Imported++
	}

	return result, nil
}

func mapFigmaType(t string) TokenType {
	switch strings.ToLower(t) {
	case "color":
		return TokenColor
	case "float", "number":
		return TokenSpacing
	case "string":
		return TokenOther
	default:
		return TokenOther
	}
}

// GenerateConstraints generates JSON Schema constraints from a token set.
// It produces enum/const/pattern constraints suitable for use in primitive config schemas.
func GenerateConstraints(tokens *TokenSet) map[string]interface{} {
	constraints := make(map[string]interface{})

	// Group tokens by type
	byType := make(map[TokenType][]*DesignToken)
	for _, t := range tokens.Tokens {
		byType[t.Type] = append(byType[t.Type], t)
	}

	for tokenType, typeTokens := range byType {
		values := make([]interface{}, 0, len(typeTokens))
		for _, t := range typeTokens {
			values = append(values, t.Value)
		}

		key := string(tokenType)
		constraints[key] = map[string]interface{}{
			"type":        "string",
			"enum":        values,
			"description": fmt.Sprintf("Valid %s token values", tokenType),
		}
	}

	return constraints
}

// DetectDrift compares two token sets and reports additions, removals, and modifications.
func DetectDrift(baseline, current *TokenSet) *DriftResult {
	result := &DriftResult{}

	baseTokens := make(map[string]*DesignToken)
	for _, t := range baseline.Tokens {
		baseTokens[t.Name] = t
	}

	currTokens := make(map[string]*DesignToken)
	for _, t := range current.Tokens {
		currTokens[t.Name] = t
	}

	// Added
	for name := range currTokens {
		if _, exists := baseTokens[name]; !exists {
			result.Added = append(result.Added, name)
		}
	}

	// Removed
	for name := range baseTokens {
		if _, exists := currTokens[name]; !exists {
			result.Removed = append(result.Removed, name)
		}
	}

	// Modified
	for name, curr := range currTokens {
		if base, exists := baseTokens[name]; exists {
			baseJSON, _ := json.Marshal(base.Value)
			currJSON, _ := json.Marshal(curr.Value)
			if string(baseJSON) != string(currJSON) {
				result.Modified = append(result.Modified, name)
			}
		}
	}

	sort.Strings(result.Added)
	sort.Strings(result.Removed)
	sort.Strings(result.Modified)

	result.HasDrift = len(result.Added) > 0 || len(result.Removed) > 0 || len(result.Modified) > 0
	return result
}

// ValidateTokens checks that all tokens in a set have valid names and values.
func ValidateTokens(tokens *TokenSet) []string {
	var errors []string

	seen := make(map[string]bool)
	for _, t := range tokens.Tokens {
		if t.Name == "" {
			errors = append(errors, "token with empty name found")
			continue
		}
		if t.Value == nil {
			errors = append(errors, fmt.Sprintf("token %q has nil value", t.Name))
		}
		if seen[t.Name] {
			errors = append(errors, fmt.Sprintf("duplicate token name: %q", t.Name))
		}
		seen[t.Name] = true
	}

	return errors
}
