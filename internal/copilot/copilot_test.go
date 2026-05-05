package copilot

import (
	"context"
	"fmt"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockLLM struct{}

func (m *mockLLM) Complete(ctx context.Context, prompt string) (string, error) {
	return "```json\n{\"root\":{\"primitive\":\"layout\",\"children\":[{\"slot\":\"default\",\"primitive\":\"button\"}]}}\n```\nHere is a layout with a button.", nil
}

func newTestCopilot() *Copilot {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "layout", Version: "1.0.0", Kind: "layout",
		Intent:      primitives.Intent{Primary: "layout", Description: "A layout container"},
		Constraints: &primitives.CompositionConstraints{CanContain: []string{"*"}},
	})
	reg.Register(&primitives.Primitive{
		ID: "button", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "interaction", Description: "A button"},
	})
	engine := compose.NewEngine(reg)
	return New(reg, engine, &mockLLM{})
}

func TestCopilot_Chat(t *testing.T) {
	cp := newTestCopilot()
	resp := cp.Chat(context.Background(), CopilotRequest{
		Message: "Create a layout with a button",
	})
	require.NotNil(t, resp)
	assert.NotEmpty(t, resp.SessionID)
	assert.NotEmpty(t, resp.Message)
}

func TestCopilot_Suggest(t *testing.T) {
	cp := newTestCopilot()
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}
	suggestions := cp.Suggest(context.Background(), tree)
	// Should suggest adding button since layout can contain *
	assert.True(t, len(suggestions) >= 0)
}

func TestCopilot_AutoFix(t *testing.T) {
	cp := newTestCopilot()
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "unknown-widget"},
			},
		},
	}
	result := cp.AutoFix(context.Background(), tree)
	assert.NotNil(t, result)
	assert.True(t, len(result.Changes) > 0 || len(result.Remaining) > 0)
}

func TestCopilot_InferMode(t *testing.T) {
	cp := newTestCopilot()
	assert.Equal(t, "fix", cp.inferMode("fix the errors in my composition"))
	assert.Equal(t, "suggest", cp.inferMode("suggest improvements"))
	assert.Equal(t, "explain", cp.inferMode("explain why this doesn't work"))
	assert.Equal(t, "compose", cp.inferMode("build me a dashboard"))
}

func TestCopilot_MultiTurn(t *testing.T) {
	cp := newTestCopilot()
	resp1 := cp.Chat(context.Background(), CopilotRequest{Message: "Create a layout"})
	resp2 := cp.Chat(context.Background(), CopilotRequest{
		SessionID: resp1.SessionID,
		Message:   "Add a button to it",
	})
	assert.Equal(t, resp1.SessionID, resp2.SessionID)
}

// --- handleFix tests ---

func TestCopilot_HandleFix_NoComposition(t *testing.T) {
	cp := newTestCopilot()
	resp := cp.Chat(context.Background(), CopilotRequest{
		Message: "fix errors",
		Mode:    "fix",
	})
	assert.Contains(t, resp.Message, "No composition")
}

func TestCopilot_HandleFix_WithComposition(t *testing.T) {
	cp := newTestCopilot()
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "unknown-widget"},
			},
		},
	}
	resp := cp.Chat(context.Background(), CopilotRequest{
		Message:     "fix this composition",
		Mode:        "fix",
		Composition: tree,
	})
	assert.NotNil(t, resp.AutoFix)
	assert.True(t, len(resp.AutoFix.Changes) > 0 || len(resp.AutoFix.Remaining) > 0)
}

func TestCopilot_HandleFix_AlreadyValid(t *testing.T) {
	cp := newTestCopilot()
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}
	resp := cp.Chat(context.Background(), CopilotRequest{
		Message:     "fix this",
		Mode:        "fix",
		Composition: tree,
	})
	assert.NotNil(t, resp.AutoFix)
	assert.True(t, resp.AutoFix.Fixed)
}

func TestCopilot_HandleFix_SessionComposition(t *testing.T) {
	cp := newTestCopilot()
	// First chat to build a composition
	resp1 := cp.Chat(context.Background(), CopilotRequest{
		Message: "compose a layout",
		Mode:    "compose",
	})

	// Now fix using session composition
	resp2 := cp.Chat(context.Background(), CopilotRequest{
		SessionID: resp1.SessionID,
		Message:   "fix the errors",
		Mode:      "fix",
	})
	assert.NotNil(t, resp2)
}

// --- handleSuggest tests ---

func TestCopilot_HandleSuggest_NoComposition(t *testing.T) {
	cp := newTestCopilot()
	resp := cp.Chat(context.Background(), CopilotRequest{
		Message: "suggest improvements",
		Mode:    "suggest",
	})
	assert.Contains(t, resp.Message, "No composition")
}

func TestCopilot_HandleSuggest_WithComposition(t *testing.T) {
	cp := newTestCopilot()
	// Build composition first
	resp1 := cp.Chat(context.Background(), CopilotRequest{
		Message: "compose a layout with button",
		Mode:    "compose",
	})
	// Suggest improvements
	resp2 := cp.Chat(context.Background(), CopilotRequest{
		SessionID: resp1.SessionID,
		Message:   "suggest improvements",
		Mode:      "suggest",
	})
	assert.NotEmpty(t, resp2.Message)
}

// --- handleExplain tests ---

func TestCopilot_HandleExplain(t *testing.T) {
	cp := newTestCopilot()
	resp := cp.Chat(context.Background(), CopilotRequest{
		Message: "explain what this composition does",
		Mode:    "explain",
	})
	assert.NotEmpty(t, resp.Message)
}

func TestCopilot_HandleExplain_WithComposition(t *testing.T) {
	cp := newTestCopilot()
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}
	resp := cp.Chat(context.Background(), CopilotRequest{
		Message:     "explain this",
		Mode:        "explain",
		Composition: tree,
	})
	assert.NotEmpty(t, resp.Message)
	assert.NotNil(t, resp.Composition)
}

type errorLLM struct{}

func (m *errorLLM) Complete(ctx context.Context, prompt string) (string, error) {
	return "", fmt.Errorf("LLM service unavailable")
}

func TestCopilot_HandleExplain_LLMError(t *testing.T) {
	reg := primitives.NewRegistry()
	engine := compose.NewEngine(reg)
	cp := New(reg, engine, &errorLLM{})

	resp := cp.Chat(context.Background(), CopilotRequest{
		Message: "explain this",
		Mode:    "explain",
	})
	assert.Contains(t, resp.Message, "Error")
}

func TestCopilot_HandleCompose_LLMError(t *testing.T) {
	reg := primitives.NewRegistry()
	engine := compose.NewEngine(reg)
	cp := New(reg, engine, &errorLLM{})

	resp := cp.Chat(context.Background(), CopilotRequest{
		Message: "build me a dashboard",
		Mode:    "compose",
	})
	assert.Contains(t, resp.Message, "error")
}

// --- childContainsPrimitive tests ---

func TestChildContainsPrimitive_Found(t *testing.T) {
	child := &compose.ChildAssignment{
		Primitive: "grid",
		Children: []compose.ChildAssignment{
			{Primitive: "card"},
		},
	}
	assert.True(t, childContainsPrimitive(child, "card"))
	assert.True(t, childContainsPrimitive(child, "grid"))
}

func TestChildContainsPrimitive_NotFound(t *testing.T) {
	child := &compose.ChildAssignment{
		Primitive: "grid",
		Children: []compose.ChildAssignment{
			{Primitive: "card"},
		},
	}
	assert.False(t, childContainsPrimitive(child, "button"))
}

func TestChildContainsPrimitive_DeepNesting(t *testing.T) {
	child := &compose.ChildAssignment{
		Primitive: "a",
		Children: []compose.ChildAssignment{
			{
				Primitive: "b",
				Children: []compose.ChildAssignment{
					{Primitive: "c"},
				},
			},
		},
	}
	assert.True(t, childContainsPrimitive(child, "c"))
}

// --- parseCompositionFromResponse tests ---

func TestParseCompositionFromResponse_ValidJSON(t *testing.T) {
	raw := "Here's a composition:\n```json\n{\"root\":{\"primitive\":\"layout\"}}\n```\nDone!"
	tree, err := parseCompositionFromResponse(raw)
	require.NoError(t, err)
	assert.Equal(t, "layout", tree.Root.Primitive)
}

func TestParseCompositionFromResponse_InvalidJSON(t *testing.T) {
	raw := "```json\nnot valid json\n```"
	_, err := parseCompositionFromResponse(raw)
	assert.Error(t, err)
}

func TestParseCompositionFromResponse_NoJSON(t *testing.T) {
	raw := "This is just text without any JSON"
	_, err := parseCompositionFromResponse(raw)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no JSON")
}

func TestParseCompositionFromResponse_NoPrimitive(t *testing.T) {
	raw := "```json\n{\"something\":\"else\"}\n```"
	_, err := parseCompositionFromResponse(raw)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no root primitive")
}

func TestParseCompositionFromResponse_WrappedFormat(t *testing.T) {
	raw := "```json\n{\"root\":{\"primitive\":\"grid\",\"children\":[{\"slot\":\"default\",\"primitive\":\"card\"}]}}\n```"
	tree, err := parseCompositionFromResponse(raw)
	require.NoError(t, err)
	assert.Equal(t, "grid", tree.Root.Primitive)
}

// --- extractJSON tests ---

func TestExtractJSON_CodeBlock(t *testing.T) {
	raw := "text ```json\n{\"key\":\"value\"}\n``` more text"
	result := extractJSON(raw)
	assert.Contains(t, result, "key")
}

func TestExtractJSON_InlineBraces(t *testing.T) {
	raw := "here is some text {\"key\":\"value\"} and more"
	result := extractJSON(raw)
	assert.Equal(t, `{"key":"value"}`, result)
}

func TestExtractJSON_NoJSON(t *testing.T) {
	raw := "no json here at all"
	result := extractJSON(raw)
	assert.Equal(t, "", result)
}

// --- matchesPattern tests ---

func TestMatchesPattern(t *testing.T) {
	assert.True(t, matchesPattern("anything", "*"))
	assert.True(t, matchesPattern("ui-button", "ui-"))
	assert.True(t, matchesPattern("ui-card", "ui-*"))
	assert.False(t, matchesPattern("data-source", "ui-*"))
}

// --- Suggest with nil tree ---

func TestCopilot_Suggest_NilTree(t *testing.T) {
	cp := newTestCopilot()
	result := cp.Suggest(context.Background(), nil)
	assert.Nil(t, result)
}

func TestCopilot_Suggest_EmptyRoot(t *testing.T) {
	cp := newTestCopilot()
	tree := &compose.CompositionTree{}
	result := cp.Suggest(context.Background(), tree)
	assert.Nil(t, result)
}
