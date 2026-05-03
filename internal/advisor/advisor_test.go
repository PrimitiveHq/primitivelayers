package advisor

import (
	"context"
	"fmt"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockLLM implements LLMClient for testing
type mockLLM struct {
	responses []string
	callCount int
}

func (m *mockLLM) Complete(ctx context.Context, prompt string) (string, error) {
	if m.callCount >= len(m.responses) {
		return "", fmt.Errorf("no more responses")
	}
	resp := m.responses[m.callCount]
	m.callCount++
	return resp, nil
}

func setupTestAdvisor(llm LLMClient) *Advisor {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "layout-grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "arrange", Description: "Grid layout"},
		Constraints: &primitives.CompositionConstraints{
			CanContain: []string{"*"},
		},
	})
	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display", Description: "Metric display"},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"layout-*"},
		},
	})

	engine := compose.NewEngine(reg)
	return NewAdvisor(reg, engine, llm, 3)
}

func TestAdviseValidComposition(t *testing.T) {
	llm := &mockLLM{
		responses: []string{
			"Here's a dashboard:\n```json\n{\"root\":{\"primitive\":\"layout-grid\",\"config\":{\"columns\":2},\"children\":[{\"slot\":\"default\",\"primitive\":\"metric-card\",\"config\":{\"title\":\"Revenue\"}}]}}\n```\nThis creates a simple dashboard.",
		},
	}

	advisor := setupTestAdvisor(llm)
	resp := advisor.Advise(context.Background(), AdvisRequest{Intent: "show me a revenue dashboard"})

	assert.True(t, resp.Valid)
	require.NotNil(t, resp.Composition)
	assert.Equal(t, "layout-grid", resp.Composition.Root.Primitive)
	assert.Equal(t, 1, resp.Attempts)
}

func TestAdviseSelfCorrection(t *testing.T) {
	llm := &mockLLM{
		responses: []string{
			// First attempt: invalid primitive
			"```json\n{\"root\":{\"primitive\":\"nonexistent\"}}\n```",
			// Second attempt: valid composition
			"```json\n{\"root\":{\"primitive\":\"layout-grid\",\"children\":[]}}\n```",
		},
	}

	advisor := setupTestAdvisor(llm)
	resp := advisor.Advise(context.Background(), AdvisRequest{Intent: "create a layout"})

	assert.True(t, resp.Valid)
	assert.Equal(t, 2, resp.Attempts)
}

func TestAdviseAllRetriesFail(t *testing.T) {
	llm := &mockLLM{
		responses: []string{
			"```json\n{\"root\":{\"primitive\":\"nonexistent\"}}\n```",
			"```json\n{\"root\":{\"primitive\":\"nonexistent\"}}\n```",
			"```json\n{\"root\":{\"primitive\":\"nonexistent\"}}\n```",
		},
	}

	advisor := setupTestAdvisor(llm)
	resp := advisor.Advise(context.Background(), AdvisRequest{Intent: "invalid"})

	assert.False(t, resp.Valid)
	assert.Equal(t, 3, resp.Attempts)
	assert.NotEmpty(t, resp.Errors)
}

func TestAdviseLLMError(t *testing.T) {
	llm := &mockLLM{responses: []string{}}

	advisor := setupTestAdvisor(llm)
	resp := advisor.Advise(context.Background(), AdvisRequest{Intent: "test"})

	assert.False(t, resp.Valid)
	assert.Equal(t, 1, resp.Attempts)
}

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "json code block",
			input:    "Here:\n```json\n{\"key\":\"value\"}\n```\nDone.",
			expected: `{"key":"value"}`,
		},
		{
			name:     "plain code block",
			input:    "```\n{\"key\":\"value\"}\n```",
			expected: `{"key":"value"}`,
		},
		{
			name:     "raw JSON",
			input:    "Some text {\"key\":\"value\"} more text",
			expected: `{"key":"value"}`,
		},
		{
			name:     "no JSON",
			input:    "no json here",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := extractJSON(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestBuildPrompt(t *testing.T) {
	advisor := setupTestAdvisor(&mockLLM{})
	prompt := advisor.buildPrompt(AdvisRequest{Intent: "show dashboard"})

	assert.Contains(t, prompt, "layout-grid")
	assert.Contains(t, prompt, "metric-card")
	assert.Contains(t, prompt, "show dashboard")
}
