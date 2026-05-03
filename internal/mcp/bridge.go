package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// Bridge translates between PrimitiveLayers primitives and MCP tool definitions.
type Bridge struct {
	registry *primitives.Registry
	engine   *compose.Engine
	info     ServerInfo
}

// NewBridge creates a new MCP bridge backed by the given registry and compose engine.
func NewBridge(registry *primitives.Registry, engine *compose.Engine, name, version string) *Bridge {
	return &Bridge{
		registry: registry,
		engine:   engine,
		info:     ServerInfo{Name: name, Version: version},
	}
}

// HandleMessage processes a JSON-RPC request and returns a response.
func (b *Bridge) HandleMessage(ctx context.Context, raw json.RawMessage) *Response {
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return &Response{
			JSONRPC: "2.0",
			Error:   &RPCError{Code: ErrCodeParse, Message: "parse error"},
		}
	}

	if req.JSONRPC != "2.0" {
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeInvalidRequest, Message: "invalid jsonrpc version"},
		}
	}

	switch req.Method {
	case "initialize":
		return b.handleInitialize(req)
	case "notifications/initialized":
		return nil // no response for notifications
	case "tools/list":
		return b.handleToolsList(req)
	case "tools/call":
		return b.handleToolsCall(ctx, req)
	case "ping":
		return &Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]interface{}{}}
	default:
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeMethodNotFound, Message: fmt.Sprintf("method not found: %s", req.Method)},
		}
	}
}

func (b *Bridge) handleInitialize(req Request) *Response {
	return &Response{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: InitializeResult{
			ProtocolVersion: ProtocolVersion,
			Capabilities: ServerCapabilities{
				Tools: &ToolCapability{ListChanged: false},
			},
			ServerInfo: b.info,
		},
	}
}

func (b *Bridge) handleToolsList(req Request) *Response {
	tools := b.buildToolsList()
	return &Response{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  ToolsListResult{Tools: tools},
	}
}

// buildToolsList maps all registered PL primitives to MCP tool definitions,
// plus built-in tools for discovery and composition.
func (b *Bridge) buildToolsList() []Tool {
	tools := []Tool{
		{
			Name:        "pl_discover",
			Description: "Discover available PrimitiveLayers primitives and server capabilities",
			InputSchema: InputSchema{
				Type:       "object",
				Properties: map[string]interface{}{},
			},
		},
		{
			Name:        "pl_list_primitives",
			Description: "List registered primitives with optional filtering by kind or intent",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"kind":   map[string]interface{}{"type": "string", "description": "Filter by primitive kind (ui, layout, data_source, logic, composite)"},
					"intent": map[string]interface{}{"type": "string", "description": "Filter by primary intent"},
				},
			},
		},
		{
			Name:        "pl_get_primitive",
			Description: "Get the full definition of a primitive by ID",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"id": map[string]interface{}{"type": "string", "description": "Primitive ID"},
				},
				Required: []string{"id"},
			},
		},
		{
			Name:        "pl_validate_composition",
			Description: "Validate a composition tree against registered primitives and constraints",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"composition": map[string]interface{}{"type": "object", "description": "Composition tree with root, data_pipes, and metadata"},
				},
				Required: []string{"composition"},
			},
		},
		{
			Name:        "pl_get_constraints",
			Description: "Get composition constraints for a specific primitive",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"id": map[string]interface{}{"type": "string", "description": "Primitive ID"},
				},
				Required: []string{"id"},
			},
		},
	}

	// Map each registered primitive as a composable tool
	for _, p := range b.registry.List() {
		tool := b.primitiveToTool(p)
		tools = append(tools, tool)
	}

	return tools
}

// primitiveToTool converts a PL primitive into an MCP tool definition.
func (b *Bridge) primitiveToTool(p *primitives.Primitive) Tool {
	desc := fmt.Sprintf("[%s] %s", p.Kind, p.Intent.Description)
	if len(desc) > 200 {
		desc = desc[:197] + "..."
	}

	props := map[string]interface{}{
		"config": map[string]interface{}{
			"type":        "object",
			"description": "Configuration for this primitive instance",
		},
	}

	// Include config schema properties if available
	if p.Schema.Config != nil {
		if configProps, ok := p.Schema.Config["properties"]; ok {
			props["config"] = map[string]interface{}{
				"type":        "object",
				"description": "Configuration for this primitive instance",
				"properties":  configProps,
			}
		}
	}

	return Tool{
		Name:        "pl_use_" + sanitizeToolName(p.ID),
		Description: desc,
		InputSchema: InputSchema{
			Type:       "object",
			Properties: props,
		},
	}
}

func (b *Bridge) handleToolsCall(ctx context.Context, req Request) *Response {
	paramsBytes, err := json.Marshal(req.Params)
	if err != nil {
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeInvalidParams, Message: "invalid params"},
		}
	}

	var params ToolCallParams
	if err := json.Unmarshal(paramsBytes, &params); err != nil {
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeInvalidParams, Message: "invalid params structure"},
		}
	}

	var result interface{}
	var callErr error

	switch {
	case params.Name == "pl_discover":
		result = b.callDiscover()
	case params.Name == "pl_list_primitives":
		result = b.callListPrimitives(params.Arguments)
	case params.Name == "pl_get_primitive":
		result, callErr = b.callGetPrimitive(params.Arguments)
	case params.Name == "pl_validate_composition":
		result, callErr = b.callValidateComposition(ctx, params.Arguments)
	case params.Name == "pl_get_constraints":
		result, callErr = b.callGetConstraints(params.Arguments)
	case strings.HasPrefix(params.Name, "pl_use_"):
		result, callErr = b.callUsePrimitive(params.Name, params.Arguments)
	default:
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeMethodNotFound, Message: fmt.Sprintf("unknown tool: %s", params.Name)},
		}
	}

	if callErr != nil {
		text, _ := json.MarshalIndent(map[string]string{"error": callErr.Error()}, "", "  ")
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: ToolCallResult{
				Content: []ContentBlock{{Type: "text", Text: string(text)}},
				IsError: true,
			},
		}
	}

	text, _ := json.MarshalIndent(result, "", "  ")
	return &Response{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: ToolCallResult{
			Content: []ContentBlock{{Type: "text", Text: string(text)}},
		},
	}
}

func (b *Bridge) callDiscover() interface{} {
	prims := b.registry.List()
	summaries := make([]primitives.PrimitiveSummary, 0, len(prims))
	for _, p := range prims {
		summaries = append(summaries, p.ToSummary())
	}
	return map[string]interface{}{
		"protocol_version": "1.0.0",
		"server":           b.info,
		"primitives_count": len(prims),
		"primitives":       summaries,
	}
}

func (b *Bridge) callListPrimitives(args map[string]interface{}) interface{} {
	prims := b.registry.List()

	if kind, ok := args["kind"].(string); ok && kind != "" {
		filtered := make([]*primitives.Primitive, 0)
		for _, p := range prims {
			if string(p.Kind) == kind {
				filtered = append(filtered, p)
			}
		}
		prims = filtered
	}

	if intent, ok := args["intent"].(string); ok && intent != "" {
		filtered := make([]*primitives.Primitive, 0)
		for _, p := range prims {
			if p.Intent.Primary == intent {
				filtered = append(filtered, p)
			}
		}
		prims = filtered
	}

	summaries := make([]primitives.PrimitiveSummary, 0, len(prims))
	for _, p := range prims {
		summaries = append(summaries, p.ToSummary())
	}
	return map[string]interface{}{
		"total":      len(summaries),
		"primitives": summaries,
	}
}

func (b *Bridge) callGetPrimitive(args map[string]interface{}) (interface{}, error) {
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return nil, fmt.Errorf("missing required parameter: id")
	}

	p, exists := b.registry.Get(id)
	if !exists {
		return nil, fmt.Errorf("primitive not found: %s", id)
	}
	return p, nil
}

func (b *Bridge) callValidateComposition(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	compData, ok := args["composition"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: composition")
	}

	// Re-marshal and unmarshal into the proper request type
	compBytes, err := json.Marshal(compData)
	if err != nil {
		return nil, fmt.Errorf("invalid composition data: %w", err)
	}

	var tree compose.CompositionTree
	if err := json.Unmarshal(compBytes, &tree); err != nil {
		return nil, fmt.Errorf("invalid composition structure: %w", err)
	}

	req := compose.ValidateRequest{
		Composition: tree,
	}
	result := b.engine.Validate(ctx, req)
	return result, nil
}

func (b *Bridge) callGetConstraints(args map[string]interface{}) (interface{}, error) {
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return nil, fmt.Errorf("missing required parameter: id")
	}

	p, exists := b.registry.Get(id)
	if !exists {
		return nil, fmt.Errorf("primitive not found: %s", id)
	}
	return map[string]interface{}{
		"id":          p.ID,
		"constraints": p.Constraints,
	}, nil
}

func (b *Bridge) callUsePrimitive(toolName string, args map[string]interface{}) (interface{}, error) {
	// Extract primitive ID from tool name: pl_use_{id} where dashes were replaced with underscores
	primID := strings.TrimPrefix(toolName, "pl_use_")
	primID = strings.ReplaceAll(primID, "_", "-")

	p, exists := b.registry.Get(primID)
	if !exists {
		return nil, fmt.Errorf("primitive not found: %s", primID)
	}

	return map[string]interface{}{
		"primitive": p.ID,
		"version":   p.Version,
		"kind":      p.Kind,
		"config":    args["config"],
		"schema":    p.Schema,
		"hint":      "Use pl_validate_composition to validate a full composition tree using this primitive",
	}, nil
}

// sanitizeToolName converts a primitive ID to a valid MCP tool name suffix.
func sanitizeToolName(id string) string {
	return strings.ReplaceAll(id, "-", "_")
}
