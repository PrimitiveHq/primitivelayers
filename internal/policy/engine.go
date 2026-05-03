// Package policy implements a rule-based composition policy engine for
// enterprise governance, including security-tier restrictions, role-based
// primitive access, audit logging, and compliance enforcement.
package policy

import (
	"fmt"
	"path"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
)

// Effect is the policy decision: allow or deny.
type Effect string

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

// Rule is a single policy rule with conditions and an effect.
type Rule struct {
	ID          string      `json:"id"`
	Description string      `json:"description,omitempty"`
	Effect      Effect      `json:"effect"`
	Conditions  []Condition `json:"conditions"`
	Priority    int         `json:"priority,omitempty"`
}

// Condition specifies a condition for a policy rule.
type Condition struct {
	Field    string      `json:"field"`    // "primitive.kind", "primitive.id", "user.role", "security_tier"
	Operator string      `json:"operator"` // "equals", "not_equals", "in", "not_in", "matches"
	Value    interface{} `json:"value"`
}

// Policy is a named collection of rules.
type Policy struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Rules       []Rule    `json:"rules"`
	Enabled     bool      `json:"enabled"`
	Tags        []string  `json:"tags,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// EvalContext provides context for policy evaluation.
type EvalContext struct {
	UserRole     string            `json:"user_role,omitempty"`
	SecurityTier string            `json:"security_tier,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
}

// Decision is the result of evaluating a composition against policies.
type Decision struct {
	Allowed    bool              `json:"allowed"`
	Violations []Violation       `json:"violations,omitempty"`
	AuditEntry *AuditEntry       `json:"audit_entry,omitempty"`
}

// Violation describes a policy violation found during evaluation.
type Violation struct {
	PolicyID    string `json:"policy_id"`
	RuleID      string `json:"rule_id"`
	Description string `json:"description"`
	PrimitiveID string `json:"primitive_id,omitempty"`
	Path        string `json:"path,omitempty"`
	Severity    string `json:"severity"` // "error", "warning"
}

// AuditEntry is a log entry for policy evaluation.
type AuditEntry struct {
	ID            string    `json:"id"`
	Timestamp     time.Time `json:"timestamp"`
	CompositionID string    `json:"composition_id,omitempty"`
	UserRole      string    `json:"user_role,omitempty"`
	Decision      string    `json:"decision"` // "allowed", "denied"
	Violations    int       `json:"violations"`
	PoliciesEval  int       `json:"policies_evaluated"`
}

// Engine evaluates compositions against policies.
type Engine struct {
	mu       sync.RWMutex
	policies map[string]*Policy
	audit    []AuditEntry
	maxAudit int
}

// NewEngine creates a new policy engine.
func NewEngine() *Engine {
	return &Engine{
		policies: make(map[string]*Policy),
		maxAudit: 10000,
	}
}

// AddPolicy registers a policy.
func (e *Engine) AddPolicy(p *Policy) error {
	if p.ID == "" || p.Name == "" {
		return fmt.Errorf("policy id and name are required")
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	e.policies[p.ID] = p
	return nil
}

// UpdatePolicy updates an existing policy.
func (e *Engine) UpdatePolicy(p *Policy) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, ok := e.policies[p.ID]; !ok {
		return fmt.Errorf("policy not found: %s", p.ID)
	}
	p.UpdatedAt = time.Now().UTC()
	e.policies[p.ID] = p
	return nil
}

// RemovePolicy removes a policy by ID.
func (e *Engine) RemovePolicy(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.policies, id)
}

// GetPolicy returns a policy by ID.
func (e *Engine) GetPolicy(id string) (*Policy, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	p, ok := e.policies[id]
	return p, ok
}

// ListPolicies returns all registered policies.
func (e *Engine) ListPolicies() []*Policy {
	e.mu.RLock()
	defer e.mu.RUnlock()
	result := make([]*Policy, 0, len(e.policies))
	for _, p := range e.policies {
		result = append(result, p)
	}
	return result
}

// Evaluate checks a composition against all enabled policies.
func (e *Engine) Evaluate(tree *compose.CompositionTree, ctx EvalContext) *Decision {
	e.mu.RLock()
	policies := make([]*Policy, 0)
	for _, p := range e.policies {
		if p.Enabled {
			policies = append(policies, p)
		}
	}
	e.mu.RUnlock()

	decision := &Decision{Allowed: true}
	primitiveIDs := collectPrimitiveIDs(tree)

	for _, pol := range policies {
		for _, rule := range pol.Rules {
			for _, primID := range primitiveIDs {
				if matchesRule(rule, primID, ctx) {
					if rule.Effect == EffectDeny {
						decision.Allowed = false
						decision.Violations = append(decision.Violations, Violation{
							PolicyID:    pol.ID,
							RuleID:      rule.ID,
							Description: rule.Description,
							PrimitiveID: primID,
							Severity:    "error",
						})
					}
				}
			}
		}
	}

	// Record audit entry
	entry := AuditEntry{
		Timestamp:    time.Now().UTC(),
		UserRole:     ctx.UserRole,
		Decision:     "allowed",
		Violations:   len(decision.Violations),
		PoliciesEval: len(policies),
	}
	if !decision.Allowed {
		entry.Decision = "denied"
	}
	decision.AuditEntry = &entry

	e.mu.Lock()
	e.audit = append(e.audit, entry)
	if len(e.audit) > e.maxAudit {
		e.audit = e.audit[len(e.audit)-e.maxAudit:]
	}
	e.mu.Unlock()

	return decision
}

// Simulate runs evaluation without recording to audit log.
func (e *Engine) Simulate(tree *compose.CompositionTree, ctx EvalContext) *Decision {
	e.mu.RLock()
	policies := make([]*Policy, 0)
	for _, p := range e.policies {
		if p.Enabled {
			policies = append(policies, p)
		}
	}
	e.mu.RUnlock()

	decision := &Decision{Allowed: true}
	primitiveIDs := collectPrimitiveIDs(tree)

	for _, pol := range policies {
		for _, rule := range pol.Rules {
			for _, primID := range primitiveIDs {
				if matchesRule(rule, primID, ctx) && rule.Effect == EffectDeny {
					decision.Allowed = false
					decision.Violations = append(decision.Violations, Violation{
						PolicyID:    pol.ID,
						RuleID:      rule.ID,
						Description: rule.Description,
						PrimitiveID: primID,
						Severity:    "error",
					})
				}
			}
		}
	}

	return decision
}

// AuditLog returns recent audit entries.
func (e *Engine) AuditLog(limit int) []AuditEntry {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if limit <= 0 || limit > len(e.audit) {
		limit = len(e.audit)
	}
	start := len(e.audit) - limit
	result := make([]AuditEntry, limit)
	copy(result, e.audit[start:])
	return result
}

func collectPrimitiveIDs(tree *compose.CompositionTree) []string {
	var ids []string
	if tree.Root.Primitive != "" {
		ids = append(ids, tree.Root.Primitive)
	}
	for _, child := range tree.Root.Children {
		ids = append(ids, collectChildIDs(&child)...)
	}
	return ids
}

func collectChildIDs(child *compose.ChildAssignment) []string {
	ids := []string{child.Primitive}
	for i := range child.Children {
		ids = append(ids, collectChildIDs(&child.Children[i])...)
	}
	return ids
}

func matchesRule(rule Rule, primitiveID string, ctx EvalContext) bool {
	for _, cond := range rule.Conditions {
		if !matchesCondition(cond, primitiveID, ctx) {
			return false
		}
	}
	return true
}

func matchesCondition(cond Condition, primitiveID string, ctx EvalContext) bool {
	fieldValue := resolveField(cond.Field, primitiveID, ctx)

	switch cond.Operator {
	case "equals":
		return fmt.Sprintf("%v", fieldValue) == fmt.Sprintf("%v", cond.Value)
	case "not_equals":
		return fmt.Sprintf("%v", fieldValue) != fmt.Sprintf("%v", cond.Value)
	case "in":
		if vals, ok := cond.Value.([]interface{}); ok {
			fv := fmt.Sprintf("%v", fieldValue)
			for _, v := range vals {
				if fmt.Sprintf("%v", v) == fv {
					return true
				}
			}
		}
		return false
	case "not_in":
		if vals, ok := cond.Value.([]interface{}); ok {
			fv := fmt.Sprintf("%v", fieldValue)
			for _, v := range vals {
				if fmt.Sprintf("%v", v) == fv {
					return false
				}
			}
		}
		return true
	case "matches":
		if pattern, ok := cond.Value.(string); ok {
			matched, _ := path.Match(pattern, fmt.Sprintf("%v", fieldValue))
			return matched
		}
		return false
	default:
		return false
	}
}

func resolveField(field, primitiveID string, ctx EvalContext) interface{} {
	switch field {
	case "primitive.id":
		return primitiveID
	case "user.role":
		return ctx.UserRole
	case "security_tier":
		return ctx.SecurityTier
	default:
		if ctx.Labels != nil {
			if v, ok := ctx.Labels[field]; ok {
				return v
			}
		}
		return ""
	}
}
