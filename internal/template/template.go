// Package template provides composition templates with parameterized values,
// built-in starter templates, and a template publishing/installation system.
package template

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Template defines a parameterized composition template.
type Template struct {
	Name        string           `json:"name"`
	Version     string           `json:"version"`
	Description string           `json:"description"`
	Author      string           `json:"author,omitempty"`
	Tags        []string         `json:"tags,omitempty"`
	Parameters  []Parameter      `json:"parameters"`
	Composition json.RawMessage  `json:"composition"`
	CreatedAt   time.Time        `json:"created_at,omitempty"`
}

// Parameter defines a template parameter that can be filled in.
type Parameter struct {
	Name         string      `json:"name"`
	Description  string      `json:"description"`
	Type         string      `json:"type"` // string, number, boolean, array
	Default      interface{} `json:"default,omitempty"`
	Required     bool        `json:"required"`
	Enum         []string    `json:"enum,omitempty"`
}

// TemplateInfo is a lightweight listing of a template.
type TemplateInfo struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Tags        []string `json:"tags,omitempty"`
}

// Resolve applies parameter values to a template and produces a composition JSON.
func (t *Template) Resolve(params map[string]interface{}) (json.RawMessage, error) {
	// Validate required parameters
	for _, p := range t.Parameters {
		val, ok := params[p.Name]
		if !ok || val == nil {
			if p.Required && p.Default == nil {
				return nil, fmt.Errorf("required parameter %q is missing", p.Name)
			}
			if p.Default != nil {
				params[p.Name] = p.Default
			}
		}
	}

	// Simple string replacement in the composition JSON
	result := string(t.Composition)
	for key, val := range params {
		placeholder := "{{" + key + "}}"
		strVal := fmt.Sprintf("%v", val)
		result = strings.ReplaceAll(result, placeholder, strVal)
	}

	// Validate the result is valid JSON
	var check json.RawMessage
	if err := json.Unmarshal([]byte(result), &check); err != nil {
		return nil, fmt.Errorf("resolved template is not valid JSON: %w", err)
	}

	return json.RawMessage(result), nil
}

// builtinTemplates returns the 5 starter templates.
func builtinTemplates() map[string]*Template {
	return map[string]*Template{
		"dashboard": {
			Name: "dashboard", Version: "1.0.0",
			Description: "A dashboard layout with metric cards and charts",
			Tags:        []string{"dashboard", "monitoring"},
			Parameters: []Parameter{
				{Name: "title", Description: "Dashboard title", Type: "string", Default: "My Dashboard", Required: false},
				{Name: "columns", Description: "Grid columns", Type: "number", Default: 3, Required: false},
			},
			Composition: json.RawMessage(`{
  "root": {
    "primitive": "layout-grid",
    "config": {"columns": {{columns}}, "title": "{{title}}"},
    "children": [
      {"slot": "default", "primitive": "metric-card", "config": {"metric": "total_users"}},
      {"slot": "default", "primitive": "metric-card", "config": {"metric": "revenue"}},
      {"slot": "default", "primitive": "timeseries-chart", "config": {"metric": "activity"}}
    ]
  }
}`),
		},
		"form": {
			Name: "form", Version: "1.0.0",
			Description: "A form layout with input fields and submit action",
			Tags:        []string{"form", "input"},
			Parameters: []Parameter{
				{Name: "form_title", Description: "Form heading", Type: "string", Default: "Contact Form", Required: false},
				{Name: "fields", Description: "Number of fields", Type: "number", Default: 3, Required: false},
			},
			Composition: json.RawMessage(`{
  "root": {
    "primitive": "layout-stack",
    "config": {"title": "{{form_title}}", "direction": "vertical"},
    "children": [
      {"slot": "default", "primitive": "text-input", "config": {"label": "Name", "required": true}},
      {"slot": "default", "primitive": "text-input", "config": {"label": "Email", "type": "email"}},
      {"slot": "default", "primitive": "submit-button", "config": {"label": "Submit"}}
    ]
  }
}`),
		},
		"wizard": {
			Name: "wizard", Version: "1.0.0",
			Description: "A multi-step wizard with navigation",
			Tags:        []string{"wizard", "stepper"},
			Parameters: []Parameter{
				{Name: "steps", Description: "Number of wizard steps", Type: "number", Default: 3, Required: false},
			},
			Composition: json.RawMessage(`{
  "root": {
    "primitive": "wizard-container",
    "config": {"steps": {{steps}}},
    "children": [
      {"slot": "step", "primitive": "wizard-step", "config": {"title": "Step 1", "index": 0}},
      {"slot": "step", "primitive": "wizard-step", "config": {"title": "Step 2", "index": 1}},
      {"slot": "step", "primitive": "wizard-step", "config": {"title": "Step 3", "index": 2}}
    ]
  }
}`),
		},
		"settings-page": {
			Name: "settings-page", Version: "1.0.0",
			Description: "A settings page with grouped configuration sections",
			Tags:        []string{"settings", "configuration"},
			Parameters: []Parameter{
				{Name: "page_title", Description: "Settings page title", Type: "string", Default: "Settings", Required: false},
			},
			Composition: json.RawMessage(`{
  "root": {
    "primitive": "layout-stack",
    "config": {"title": "{{page_title}}", "direction": "vertical", "spacing": "large"},
    "children": [
      {"slot": "default", "primitive": "settings-section", "config": {"title": "General"}},
      {"slot": "default", "primitive": "settings-section", "config": {"title": "Notifications"}},
      {"slot": "default", "primitive": "settings-section", "config": {"title": "Privacy"}}
    ]
  }
}`),
		},
		"data-table-view": {
			Name: "data-table-view", Version: "1.0.0",
			Description: "A data table with filters, sorting, and pagination",
			Tags:        []string{"table", "data", "list"},
			Parameters: []Parameter{
				{Name: "table_title", Description: "Table title", Type: "string", Default: "Data Table", Required: false},
				{Name: "page_size", Description: "Rows per page", Type: "number", Default: 25, Required: false},
			},
			Composition: json.RawMessage(`{
  "root": {
    "primitive": "layout-stack",
    "config": {"direction": "vertical"},
    "children": [
      {"slot": "default", "primitive": "search-bar", "config": {"placeholder": "Search..."}},
      {"slot": "default", "primitive": "data-table", "config": {"title": "{{table_title}}", "page_size": {{page_size}}}},
      {"slot": "default", "primitive": "pagination", "config": {"page_size": {{page_size}}}}
    ]
  }
}`),
		},
	}
}

// ListBuiltins returns info for all built-in templates.
func ListBuiltins() []TemplateInfo {
	templates := builtinTemplates()
	result := make([]TemplateInfo, 0, len(templates))
	for _, t := range templates {
		result = append(result, TemplateInfo{
			Name:        t.Name,
			Version:     t.Version,
			Description: t.Description,
			Tags:        t.Tags,
		})
	}
	return result
}

// GetBuiltin retrieves a built-in template by name.
func GetBuiltin(name string) (*Template, error) {
	templates := builtinTemplates()
	t, ok := templates[name]
	if !ok {
		return nil, fmt.Errorf("template %q not found; available: %s", name, availableNames())
	}
	return t, nil
}

func availableNames() string {
	templates := builtinTemplates()
	names := make([]string, 0, len(templates))
	for name := range templates {
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}

// LoadFromFile loads a template from a .pltemplate.json file.
func LoadFromFile(path string) (*Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file: %w", err)
	}

	var t Template
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	if t.Name == "" {
		return nil, fmt.Errorf("template must have a name")
	}

	return &t, nil
}

// SaveToFile saves a template to a .pltemplate.json file.
func SaveToFile(t *Template, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	filename := filepath.Join(dir, t.Name+".pltemplate.json")
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal template: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write template: %w", err)
	}

	return filename, nil
}
