package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestBridge() *Bridge {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent: primitives.Intent{
			Primary:     "display",
			Description: "Displays a single metric value",
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"title": map[string]interface{}{"type": "string"},
					"value": map[string]interface{}{"type": "number"},
				},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"layout-*"},
		},
	})
	reg.Register(&primitives.Primitive{
		ID:      "layout-grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent: primitives.Intent{
			Primary:     "arrange",
			Description: "Grid layout container",
		},
		Constraints: &primitives.CompositionConstraints{
			CanContain:  []string{"ui/*", "layout-*"},
			MaxChildren: 50,
		},
	})

	engine := compose.NewEngine(reg)
	return NewBridge(reg, engine, "test-server", "0.1.0")
}

func TestHandleInitialize(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.Nil(t, resp.Error)
	assert.Equal(t, float64(1), resp.ID)

	result, ok := resp.Result.(InitializeResult)
	require.True(t, ok)
	assert.Equal(t, ProtocolVersion, result.ProtocolVersion)
	assert.Equal(t, "test-server", result.ServerInfo.Name)
	assert.NotNil(t, result.Capabilities.Tools)
}

func TestHandleToolsList(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(ToolsListResult)
	require.True(t, ok)
	// 5 built-in tools + 2 primitive tools
	assert.Equal(t, 7, len(result.Tools))

	names := make(map[string]bool)
	for _, tool := range result.Tools {
		names[tool.Name] = true
	}
	assert.True(t, names["pl_discover"])
	assert.True(t, names["pl_list_primitives"])
	assert.True(t, names["pl_get_primitive"])
	assert.True(t, names["pl_validate_composition"])
	assert.True(t, names["pl_use_metric_card"])
	assert.True(t, names["pl_use_layout_grid"])
}

func TestHandleToolsCallDiscover(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"pl_discover","arguments":{}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "primitives_count")
}

func TestHandleToolsCallGetPrimitive(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"pl_get_primitive","arguments":{"id":"metric-card"}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "metric-card")
}

func TestHandleToolsCallGetPrimitiveNotFound(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"pl_get_primitive","arguments":{"id":"nonexistent"}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.True(t, result.IsError)
}

func TestHandleToolsCallListPrimitives(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"pl_list_primitives","arguments":{"kind":"ui"}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "metric-card")
}

func TestHandleUnknownMethod(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":7,"method":"unknown/method","params":{}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, ErrCodeMethodNotFound, resp.Error.Code)
}

func TestHandlePing(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":8,"method":"ping","params":{}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.Nil(t, resp.Error)
}

func TestHandleInvalidJSON(t *testing.T) {
	bridge := setupTestBridge()
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(`{invalid`))

	require.NotNil(t, resp)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, ErrCodeParse, resp.Error.Code)
}

func TestHandleNotification(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))
	assert.Nil(t, resp)
}

func TestHandleUsePrimitive(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"pl_use_metric_card","arguments":{"config":{"title":"Revenue"}}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "metric-card")
}

// --- Additional tests for callValidateComposition ---

func TestCallValidateComposition_MissingParam(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"pl_validate_composition","arguments":{}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.True(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "composition")
}

func TestCallValidateComposition_InvalidJSON(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"pl_validate_composition","arguments":{"composition":"not-an-object"}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.True(t, result.IsError)
}

func TestCallValidateComposition_ValidComposition(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"name":"pl_validate_composition","arguments":{"composition":{"root":{"primitive":"layout-grid","children":[{"slot":"default","primitive":"metric-card"}]}}}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.False(t, result.IsError)
}

// --- Additional tests for callGetConstraints ---

func TestCallGetConstraints_MissingID(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":13,"method":"tools/call","params":{"name":"pl_get_constraints","arguments":{}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.True(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "id")
}

func TestCallGetConstraints_NonExistentPrimitive(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":14,"method":"tools/call","params":{"name":"pl_get_constraints","arguments":{"id":"nonexistent"}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.True(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "not found")
}

func TestCallGetConstraints_WithConstraints(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"2.0","id":15,"method":"tools/call","params":{"name":"pl_get_constraints","arguments":{"id":"metric-card"}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "metric-card")
	assert.Contains(t, result.Content[0].Text, "constraints")
}

func TestCallGetConstraints_NilConstraints(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "no-constraints", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "test", Description: "no constraints"},
	})
	engine := compose.NewEngine(reg)
	bridge := NewBridge(reg, engine, "test", "0.1.0")

	raw := `{"jsonrpc":"2.0","id":16,"method":"tools/call","params":{"name":"pl_get_constraints","arguments":{"id":"no-constraints"}}}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	result, ok := resp.Result.(ToolCallResult)
	require.True(t, ok)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "no-constraints")
}

func TestHandleInvalidVersion(t *testing.T) {
	bridge := setupTestBridge()
	raw := `{"jsonrpc":"1.0","id":17,"method":"ping"}`
	resp := bridge.HandleMessage(context.Background(), json.RawMessage(raw))

	require.NotNil(t, resp)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, ErrCodeInvalidRequest, resp.Error.Code)
}
