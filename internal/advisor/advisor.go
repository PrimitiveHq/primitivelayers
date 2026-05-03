// Package advisor implements an LLM-powered composition advisor that takes
// natural language intents and returns valid compositions using registered
// primitives. It includes constraint-aware generation with self-correction.
package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// Config holds advisor configuration.
type Config struct {
	// LLM API endpoint (e.g., "https://api.openai.com/v1/chat/completions")
	APIURL string `json:"api_url"`
	// API key for LLM service
	APIKey string `json:"api_key"`
	// Model name (e.g., "gpt-4", "claude-3-sonnet")
	Model string `json:"model"`
	// Maximum refinement attempts for self-correction
	MaxRetries int `json:"max_retries"`
}

// AdvisRequest is the API request for composition advice.
type AdvisRequest struct {
	Intent      string            `json:"intent"`
	Preferences map[string]string `json:"preferences,omitempty"`
	MaxDepth    int               `json:"max_depth,omitempty"`
}

// AdvisResponse is the API response with the generated composition.
type AdvisResponse struct {
	Composition *compose.CompositionTree `json:"composition,omitempty"`
	Explanation string                   `json:"explanation"`
	Valid       bool                     `json:"valid"`
	Errors      []string                `json:"errors,omitempty"`
	Attempts    int                      `json:"attempts"`
}

// LLMClient is the interface for LLM API interaction (injectable for testing).
type LLMClient interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// Advisor generates compositions from natural language intents.
type Advisor struct {
	registry  *primitives.Registry
	engine    *compose.Engine
	llm       LLMClient
	maxRetries int
}

// NewAdvisor creates a new composition advisor.
func NewAdvisor(registry *primitives.Registry, engine *compose.Engine, llm LLMClient, maxRetries int) *Advisor {
	if maxRetries <= 0 {
		maxRetries = 3
	}
	return &Advisor{
		registry:   registry,
		engine:     engine,
		llm:        llm,
		maxRetries: maxRetries,
	}
}

// Advise generates a composition from a natural language intent.
func (a *Advisor) Advise(ctx context.Context, req AdvisRequest) *AdvisResponse {
	prompt := a.buildPrompt(req)

	var lastErrors []string
	for attempt := 1; attempt <= a.maxRetries; attempt++ {
		fullPrompt := prompt
		if len(lastErrors) > 0 {
			fullPrompt += "\n\nPrevious attempt had these validation errors, please fix them:\n"
			for _, e := range lastErrors {
				fullPrompt += "- " + e + "\n"
			}
		}

		raw, err := a.llm.Complete(ctx, fullPrompt)
		if err != nil {
			return &AdvisResponse{
				Explanation: "LLM API error: " + err.Error(),
				Errors:      []string{err.Error()},
				Attempts:    attempt,
			}
		}

		tree, parseErr := a.parseComposition(raw)
		if parseErr != nil {
			lastErrors = []string{parseErr.Error()}
			continue
		}

		// Validate the generated composition
		validateReq := compose.ValidateRequest{Composition: *tree}
		result := a.engine.Validate(ctx, validateReq)

		if result.Valid {
			return &AdvisResponse{
				Composition: tree,
				Explanation: extractExplanation(raw),
				Valid:       true,
				Attempts:    attempt,
			}
		}

		// Collect validation errors for self-correction
		lastErrors = make([]string, 0, len(result.Errors))
		for _, e := range result.Errors {
			lastErrors = append(lastErrors, fmt.Sprintf("[%s] %s at %s", e.Code, e.Message, e.Path))
		}
	}

	return &AdvisResponse{
		Explanation: "Failed to generate a valid composition after multiple attempts",
		Errors:      lastErrors,
		Attempts:    a.maxRetries,
	}
}

func (a *Advisor) buildPrompt(req AdvisRequest) string {
	prims := a.registry.List()
	var primDescriptions strings.Builder
	for _, p := range prims {
		primDescriptions.WriteString(fmt.Sprintf("- %s (kind: %s, intent: %s): %s\n", p.ID, p.Kind, p.Intent.Primary, p.Intent.Description))
		if p.Constraints != nil {
			if len(p.Constraints.CanContain) > 0 {
				primDescriptions.WriteString(fmt.Sprintf("  can_contain: %s\n", strings.Join(p.Constraints.CanContain, ", ")))
			}
			if len(p.Constraints.AllowedIn) > 0 {
				primDescriptions.WriteString(fmt.Sprintf("  allowed_in: %s\n", strings.Join(p.Constraints.AllowedIn, ", ")))
			}
		}
	}

	maxDepth := req.MaxDepth
	if maxDepth <= 0 {
		maxDepth = 5
	}

	return fmt.Sprintf(`You are a composition advisor for PrimitiveLayers.
Given the user's intent, create a valid composition tree using only the available primitives.

Available primitives:
%s
Rules:
- The composition must be a JSON object with a "root" field containing a primitive instance
- Each primitive instance has: "primitive" (ID string), "config" (object), "children" (array of child assignments)
- Child assignments have: "slot" (string, default "default"), "primitive" (ID), "config" (object), "children" (array)
- Maximum depth: %d
- Respect can_contain and allowed_in constraints

User intent: %s

Respond with a JSON composition wrapped in triple-backtick json code blocks, followed by a brief explanation.`,
		primDescriptions.String(), maxDepth, req.Intent)
}

func (a *Advisor) parseComposition(raw string) (*compose.CompositionTree, error) {
	// Extract JSON from code blocks
	jsonStr := extractJSON(raw)
	if jsonStr == "" {
		return nil, fmt.Errorf("no JSON composition found in response")
	}

	var tree compose.CompositionTree
	if err := json.Unmarshal([]byte(jsonStr), &tree); err != nil {
		// Try wrapping in root
		var wrapper struct {
			Root compose.PrimitiveInstance `json:"root"`
		}
		if err2 := json.Unmarshal([]byte(jsonStr), &wrapper); err2 != nil {
			return nil, fmt.Errorf("invalid JSON: %w", err)
		}
		tree.Root = wrapper.Root
	}

	if tree.Root.Primitive == "" {
		return nil, fmt.Errorf("composition has no root primitive")
	}

	return &tree, nil
}

func extractJSON(raw string) string {
	// Look for ```json blocks
	start := strings.Index(raw, "```json")
	if start != -1 {
		start += 7
		end := strings.Index(raw[start:], "```")
		if end != -1 {
			return strings.TrimSpace(raw[start : start+end])
		}
	}

	// Look for ``` blocks
	start = strings.Index(raw, "```")
	if start != -1 {
		start += 3
		end := strings.Index(raw[start:], "```")
		if end != -1 {
			content := strings.TrimSpace(raw[start : start+end])
			if strings.HasPrefix(content, "{") {
				return content
			}
		}
	}

	// Try to find raw JSON
	start = strings.Index(raw, "{")
	if start != -1 {
		end := strings.LastIndex(raw, "}")
		if end > start {
			return raw[start : end+1]
		}
	}

	return ""
}

func extractExplanation(raw string) string {
	// Get text after the last ``` block
	lastBlock := strings.LastIndex(raw, "```")
	if lastBlock != -1 && lastBlock+3 < len(raw) {
		explanation := strings.TrimSpace(raw[lastBlock+3:])
		if explanation != "" {
			return explanation
		}
	}
	return "Composition generated based on available primitives"
}

// HTTPLLMClient implements LLMClient using an HTTP API (OpenAI-compatible).
type HTTPLLMClient struct {
	apiURL string
	apiKey string
	model  string
	client *http.Client
}

// NewHTTPLLMClient creates a new HTTP-based LLM client.
func NewHTTPLLMClient(apiURL, apiKey, model string) *HTTPLLMClient {
	return &HTTPLLMClient{
		apiURL: apiURL,
		apiKey: apiKey,
		model:  model,
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

// Complete sends a prompt to the LLM and returns the response.
func (c *HTTPLLMClient) Complete(ctx context.Context, prompt string) (string, error) {
	reqBody, _ := json.Marshal(map[string]interface{}{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens":  4096,
		"temperature": 0.3,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", c.apiURL, bytes.NewReader(reqBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("LLM API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LLM API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse LLM response: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("LLM returned no choices")
	}
	return result.Choices[0].Message.Content, nil
}
