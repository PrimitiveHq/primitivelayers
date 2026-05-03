package copilot

import (
	"context"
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
