// Package generate implements code generators that take PrimitiveLayers
// primitive definitions and produce framework-specific components
// (React, Vue, Svelte) with proper typing and constraint enforcement.
package generate

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// Framework identifies the target UI framework.
type Framework string

const (
	FrameworkReact  Framework = "react"
	FrameworkVue    Framework = "vue"
	FrameworkSvelte Framework = "svelte"
)

// GenerateRequest specifies what to generate.
type GenerateRequest struct {
	Primitives []*primitives.Primitive
	Framework  Framework
	OutputDir  string
}

// GenerateResult contains the generated files.
type GenerateResult struct {
	Files []GeneratedFile
}

// GeneratedFile is a single generated file.
type GeneratedFile struct {
	Path    string
	Content string
}

// Generator produces framework-specific components from primitives.
type Generator struct{}

// NewGenerator creates a new code generator.
func NewGenerator() *Generator {
	return &Generator{}
}

// Generate produces component files for the given framework.
func (g *Generator) Generate(req GenerateRequest) (*GenerateResult, error) {
	switch req.Framework {
	case FrameworkReact:
		return g.generateReact(req.Primitives)
	case FrameworkVue:
		return g.generateVue(req.Primitives)
	case FrameworkSvelte:
		return g.generateSvelte(req.Primitives)
	default:
		return nil, fmt.Errorf("unknown framework: %s", req.Framework)
	}
}

// templateData holds common template data for a primitive.
type templateData struct {
	ComponentName string
	PrimitiveID   string
	Version       string
	Kind          string
	Props         []propDef
	Slots         []slotDef
	HasChildren   bool
	Constraints   *primitives.CompositionConstraints
}

type propDef struct {
	Name     string
	Type     string
	Required bool
	Default  string
}

type slotDef struct {
	Name    string
	Accepts []string
}

func buildTemplateData(p *primitives.Primitive) templateData {
	data := templateData{
		ComponentName: toPascalCase(p.ID),
		PrimitiveID:   p.ID,
		Version:       p.Version,
		Kind:          string(p.Kind),
		Constraints:   p.Constraints,
	}

	// Extract props from config schema
	if p.Schema.Config != nil {
		if props, ok := p.Schema.Config["properties"].(map[string]interface{}); ok {
			requiredFields := extractRequired(p.Schema.Config)
			for name, schema := range props {
				prop := propDef{
					Name:     name,
					Type:     jsonSchemaToTSType(schema),
					Required: contains(requiredFields, name),
				}
				if schemaDef, ok := schema.(map[string]interface{}); ok {
					if def, exists := schemaDef["default"]; exists {
						prop.Default = fmt.Sprintf("%v", def)
					}
				}
				data.Props = append(data.Props, prop)
			}
		}
	}

	// Extract slots
	for _, slot := range p.Schema.Slots {
		data.Slots = append(data.Slots, slotDef{
			Name:    slot.Name,
			Accepts: slot.AllowedKinds,
		})
	}

	data.HasChildren = p.Constraints != nil && len(p.Constraints.CanContain) > 0

	return data
}

func extractRequired(config map[string]interface{}) []string {
	if req, ok := config["required"].([]interface{}); ok {
		result := make([]string, 0, len(req))
		for _, r := range req {
			if s, ok := r.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return nil
}

func jsonSchemaToTSType(schema interface{}) string {
	schemaDef, ok := schema.(map[string]interface{})
	if !ok {
		return "any"
	}

	schemaType, _ := schemaDef["type"].(string)
	switch schemaType {
	case "string":
		if enum, ok := schemaDef["enum"].([]interface{}); ok {
			values := make([]string, 0, len(enum))
			for _, v := range enum {
				values = append(values, fmt.Sprintf("'%v'", v))
			}
			return strings.Join(values, " | ")
		}
		return "string"
	case "number", "integer":
		return "number"
	case "boolean":
		return "boolean"
	case "array":
		if items, ok := schemaDef["items"]; ok {
			return jsonSchemaToTSType(items) + "[]"
		}
		return "any[]"
	case "object":
		return "Record<string, any>"
	default:
		return "any"
	}
}

func toPascalCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_'
	})
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func renderTemplate(name, tmplStr string, data interface{}) (string, error) {
	tmpl, err := template.New(name).Parse(tmplStr)
	if err != nil {
		return "", fmt.Errorf("template parse error: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("template execute error: %w", err)
	}
	return buf.String(), nil
}
