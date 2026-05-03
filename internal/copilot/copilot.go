// Package copilot implements an enhanced AI composition assistant with
// multi-turn conversation, smart suggestions, auto-fix capabilities,
// and organizational pattern learning.
package copilot

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// LLMClient is the interface for LLM API interaction.
type LLMClient interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// Turn represents a single conversation turn.
type Turn struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

// Session holds multi-turn conversation state.
type Session struct {
	ID          string                   `json:"id"`
	Turns       []Turn                   `json:"turns"`
	Composition *compose.CompositionTree `json:"composition,omitempty"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

// Suggestion represents a smart suggestion for composition improvement.
type Suggestion struct {
	Type        string `json:"type"` // "add_primitive", "fix_constraint", "optimize", "alternative"
	Description string `json:"description"`
	PrimitiveID string `json:"primitive_id,omitempty"`
	Reason      string `json:"reason"`
	Confidence  float64 `json:"confidence"`
}

// AutoFixResult describes the result of auto-fixing a composition.
type AutoFixResult struct {
	Fixed       bool                     `json:"fixed"`
	Original    *compose.CompositionTree `json:"original"`
	Fixed_      *compose.CompositionTree `json:"fixed_composition,omitempty"`
	Changes     []string                 `json:"changes"`
	Remaining   []string                 `json:"remaining_errors,omitempty"`
}

// CopilotRequest is the API request for copilot interaction.
type CopilotRequest struct {
	SessionID string `json:"session_id,omitempty"`
	Message   string `json:"message"`
	Mode      string `json:"mode,omitempty"` // "compose", "fix", "suggest", "explain"
	Composition *compose.CompositionTree `json:"composition,omitempty"`
}

// CopilotResponse is the API response from the copilot.
type CopilotResponse struct {
	SessionID   string                   `json:"session_id"`
	Message     string                   `json:"message"`
	Composition *compose.CompositionTree `json:"composition,omitempty"`
	Suggestions []Suggestion             `json:"suggestions,omitempty"`
	AutoFix     *AutoFixResult           `json:"auto_fix,omitempty"`
	Valid       bool                     `json:"valid"`
}

// Copilot is the enhanced AI composition assistant.
type Copilot struct {
	registry   *primitives.Registry
	engine     *compose.Engine
	llm        LLMClient
	sessions   map[string]*Session
	maxRetries int
}

// New creates a new Copilot instance.
func New(registry *primitives.Registry, engine *compose.Engine, llm LLMClient) *Copilot {
	return &Copilot{
		registry:   registry,
		engine:     engine,
		llm:        llm,
		sessions:   make(map[string]*Session),
		maxRetries: 3,
	}
}

// Chat processes a multi-turn conversation request.
func (c *Copilot) Chat(ctx context.Context, req CopilotRequest) *CopilotResponse {
	session := c.getOrCreateSession(req.SessionID)

	// Add user message to history
	session.Turns = append(session.Turns, Turn{Role: "user", Content: req.Message})
	session.UpdatedAt = time.Now().UTC()

	// If composition provided, update session
	if req.Composition != nil {
		session.Composition = req.Composition
	}

	mode := req.Mode
	if mode == "" {
		mode = c.inferMode(req.Message)
	}

	var resp *CopilotResponse
	switch mode {
	case "fix":
		resp = c.handleFix(ctx, session, req)
	case "suggest":
		resp = c.handleSuggest(ctx, session)
	case "explain":
		resp = c.handleExplain(ctx, session, req)
	default:
		resp = c.handleCompose(ctx, session, req)
	}

	resp.SessionID = session.ID

	// Add assistant response to history
	session.Turns = append(session.Turns, Turn{Role: "assistant", Content: resp.Message})

	return resp
}

// Suggest returns smart suggestions based on the current composition.
func (c *Copilot) Suggest(ctx context.Context, tree *compose.CompositionTree) []Suggestion {
	if tree == nil || tree.Root.Primitive == "" {
		return nil
	}

	var suggestions []Suggestion

	// Constraint-based suggestions
	rootPrim, ok := c.registry.Get(tree.Root.Primitive)
	if ok && rootPrim.Constraints != nil {
		if len(rootPrim.Constraints.CanContain) > 0 {
			for _, pattern := range rootPrim.Constraints.CanContain {
				// Find matching primitives not yet in composition
				for _, p := range c.registry.List() {
					if matchesPattern(p.ID, pattern) && !primitiveInTree(tree, p.ID) {
						suggestions = append(suggestions, Suggestion{
							Type:        "add_primitive",
							Description: fmt.Sprintf("Add %s to %s", p.ID, tree.Root.Primitive),
							PrimitiveID: p.ID,
							Reason:      fmt.Sprintf("%s can contain %s", tree.Root.Primitive, p.ID),
							Confidence:  0.7,
						})
					}
				}
			}
		}
	}

	// Validation-based suggestions
	req := compose.ValidateRequest{Composition: *tree}
	result := c.engine.Validate(ctx, req)
	if !result.Valid {
		for _, err := range result.Errors {
			if err.Suggestion != "" {
				suggestions = append(suggestions, Suggestion{
					Type:        "fix_constraint",
					Description: err.Suggestion,
					Reason:      err.Message,
					Confidence:  0.9,
				})
			}
		}
	}

	return suggestions
}

// AutoFix attempts to automatically fix validation errors in a composition.
func (c *Copilot) AutoFix(ctx context.Context, tree *compose.CompositionTree) *AutoFixResult {
	result := &AutoFixResult{
		Original: tree,
	}

	req := compose.ValidateRequest{Composition: *tree}
	validation := c.engine.Validate(ctx, req)
	if validation.Valid {
		result.Fixed = true
		result.Fixed_ = tree
		return result
	}

	// Deep copy for modification
	fixedData, _ := json.Marshal(tree)
	var fixed compose.CompositionTree
	json.Unmarshal(fixedData, &fixed)

	for _, err := range validation.Errors {
		switch err.Code {
		case compose.ErrUnknownPrimitive:
			// Remove unknown primitives
			removeUnknownPrimitive(&fixed, err.Primitive)
			result.Changes = append(result.Changes, fmt.Sprintf("Removed unknown primitive: %s", err.Primitive))
		case compose.ErrMaxDepthExceeded:
			result.Remaining = append(result.Remaining, "Max depth exceeded - manual restructuring needed")
		case compose.ErrConstraintViolation:
			result.Remaining = append(result.Remaining, fmt.Sprintf("Constraint violation: %s", err.Message))
		default:
			result.Remaining = append(result.Remaining, err.Message)
		}
	}

	// Re-validate
	fixReq := compose.ValidateRequest{Composition: fixed}
	fixValidation := c.engine.Validate(ctx, fixReq)
	result.Fixed = fixValidation.Valid
	result.Fixed_ = &fixed

	return result
}

func (c *Copilot) getOrCreateSession(id string) *Session {
	if id != "" {
		if s, ok := c.sessions[id]; ok {
			return s
		}
	}
	now := time.Now().UTC()
	s := &Session{
		ID:        fmt.Sprintf("copilot_%d", now.UnixMilli()),
		CreatedAt: now,
		UpdatedAt: now,
	}
	c.sessions[s.ID] = s
	return s
}

func (c *Copilot) inferMode(message string) string {
	lower := strings.ToLower(message)
	if strings.Contains(lower, "fix") || strings.Contains(lower, "error") || strings.Contains(lower, "broken") {
		return "fix"
	}
	if strings.Contains(lower, "suggest") || strings.Contains(lower, "recommend") || strings.Contains(lower, "what should") {
		return "suggest"
	}
	if strings.Contains(lower, "explain") || strings.Contains(lower, "why") || strings.Contains(lower, "what does") {
		return "explain"
	}
	return "compose"
}

func (c *Copilot) handleCompose(ctx context.Context, session *Session, req CopilotRequest) *CopilotResponse {
	prompt := c.buildConversationalPrompt(session, "compose")

	raw, err := c.llm.Complete(ctx, prompt)
	if err != nil {
		return &CopilotResponse{
			Message: "I'm sorry, I encountered an error generating the composition: " + err.Error(),
		}
	}

	tree, parseErr := parseCompositionFromResponse(raw)
	if parseErr != nil {
		return &CopilotResponse{
			Message: extractTextResponse(raw),
		}
	}

	// Validate
	validateReq := compose.ValidateRequest{Composition: *tree}
	result := c.engine.Validate(ctx, validateReq)

	session.Composition = tree

	resp := &CopilotResponse{
		Composition: tree,
		Valid:       result.Valid,
		Message:     extractTextResponse(raw),
	}

	if !result.Valid {
		resp.Suggestions = c.Suggest(ctx, tree)
	}

	return resp
}

func (c *Copilot) handleFix(ctx context.Context, session *Session, req CopilotRequest) *CopilotResponse {
	tree := req.Composition
	if tree == nil {
		tree = session.Composition
	}
	if tree == nil {
		return &CopilotResponse{
			Message: "No composition to fix. Please provide a composition or build one first.",
		}
	}

	fix := c.AutoFix(ctx, tree)
	resp := &CopilotResponse{
		AutoFix: fix,
		Valid:   fix.Fixed,
	}

	if fix.Fixed {
		resp.Composition = fix.Fixed_
		resp.Message = fmt.Sprintf("Fixed the composition! Changes made: %s", strings.Join(fix.Changes, ", "))
		session.Composition = fix.Fixed_
	} else {
		resp.Message = fmt.Sprintf("Partially fixed. Remaining issues: %s", strings.Join(fix.Remaining, "; "))
		resp.Composition = fix.Fixed_
	}

	return resp
}

func (c *Copilot) handleSuggest(ctx context.Context, session *Session) *CopilotResponse {
	if session.Composition == nil {
		return &CopilotResponse{
			Message: "No composition to analyze. Build one first with a compose request.",
		}
	}

	suggestions := c.Suggest(ctx, session.Composition)
	if len(suggestions) == 0 {
		return &CopilotResponse{
			Message: "The composition looks good! No suggestions at this time.",
			Valid:   true,
		}
	}

	var sb strings.Builder
	sb.WriteString("Here are my suggestions:\n")
	for i, s := range suggestions {
		sb.WriteString(fmt.Sprintf("%d. **%s**: %s (reason: %s)\n", i+1, s.Type, s.Description, s.Reason))
	}

	return &CopilotResponse{
		Message:     sb.String(),
		Suggestions: suggestions,
		Composition: session.Composition,
	}
}

func (c *Copilot) handleExplain(ctx context.Context, session *Session, req CopilotRequest) *CopilotResponse {
	prompt := c.buildConversationalPrompt(session, "explain")

	raw, err := c.llm.Complete(ctx, prompt)
	if err != nil {
		return &CopilotResponse{
			Message: "Error generating explanation: " + err.Error(),
		}
	}

	return &CopilotResponse{
		Message:     raw,
		Composition: session.Composition,
	}
}

func (c *Copilot) buildConversationalPrompt(session *Session, mode string) string {
	prims := c.registry.List()
	var primDescriptions strings.Builder
	for _, p := range prims {
		primDescriptions.WriteString(fmt.Sprintf("- %s (kind: %s): %s\n", p.ID, p.Kind, p.Intent.Description))
		if p.Constraints != nil {
			if len(p.Constraints.CanContain) > 0 {
				primDescriptions.WriteString(fmt.Sprintf("  can_contain: %s\n", strings.Join(p.Constraints.CanContain, ", ")))
			}
		}
	}

	var history strings.Builder
	for _, turn := range session.Turns {
		history.WriteString(fmt.Sprintf("[%s]: %s\n", turn.Role, turn.Content))
	}

	var compositionJSON string
	if session.Composition != nil {
		data, _ := json.MarshalIndent(session.Composition, "", "  ")
		compositionJSON = string(data)
	}

	return fmt.Sprintf(`You are PrimitiveLayers Copilot, an AI assistant for building compositions.
Mode: %s

Available primitives:
%s

Conversation history:
%s

Current composition:
%s

Respond helpfully. If composing, include JSON in triple-backtick json code blocks.
If explaining, be concise and reference specific primitives.
If fixing, suggest concrete changes.`, mode, primDescriptions.String(), history.String(), compositionJSON)
}

func matchesPattern(id, pattern string) bool {
	if pattern == "*" {
		return true
	}
	return strings.HasPrefix(id, strings.TrimSuffix(pattern, "*"))
}

func primitiveInTree(tree *compose.CompositionTree, primID string) bool {
	if tree.Root.Primitive == primID {
		return true
	}
	for _, child := range tree.Root.Children {
		if childContainsPrimitive(&child, primID) {
			return true
		}
	}
	return false
}

func childContainsPrimitive(child *compose.ChildAssignment, primID string) bool {
	if child.Primitive == primID {
		return true
	}
	for i := range child.Children {
		if childContainsPrimitive(&child.Children[i], primID) {
			return true
		}
	}
	return false
}

func removeUnknownPrimitive(tree *compose.CompositionTree, primID string) {
	filtered := make([]compose.ChildAssignment, 0)
	for _, child := range tree.Root.Children {
		if child.Primitive != primID {
			filtered = append(filtered, child)
		}
	}
	tree.Root.Children = filtered
}

func parseCompositionFromResponse(raw string) (*compose.CompositionTree, error) {
	jsonStr := extractJSON(raw)
	if jsonStr == "" {
		return nil, fmt.Errorf("no JSON found in response")
	}

	var tree compose.CompositionTree
	if err := json.Unmarshal([]byte(jsonStr), &tree); err != nil {
		var wrapper struct {
			Root compose.PrimitiveInstance `json:"root"`
		}
		if err2 := json.Unmarshal([]byte(jsonStr), &wrapper); err2 != nil {
			return nil, fmt.Errorf("invalid JSON: %w", err)
		}
		tree.Root = wrapper.Root
	}

	if tree.Root.Primitive == "" {
		return nil, fmt.Errorf("no root primitive")
	}
	return &tree, nil
}

func extractJSON(raw string) string {
	start := strings.Index(raw, "```json")
	if start != -1 {
		start += 7
		end := strings.Index(raw[start:], "```")
		if end != -1 {
			return strings.TrimSpace(raw[start : start+end])
		}
	}
	start = strings.Index(raw, "{")
	if start != -1 {
		end := strings.LastIndex(raw, "}")
		if end > start {
			return raw[start : end+1]
		}
	}
	return ""
}

func extractTextResponse(raw string) string {
	lastBlock := strings.LastIndex(raw, "```")
	if lastBlock != -1 && lastBlock+3 < len(raw) {
		text := strings.TrimSpace(raw[lastBlock+3:])
		if text != "" {
			return text
		}
	}
	return "Composition generated based on your request."
}
