// Package abac implements attribute-based access control for compositions and
// primitives. It evaluates policies defined in *.plpolicy.json files against
// subject attributes (role, team, env), actions, and resource patterns.
package abac

import (
	"encoding/json"
	"fmt"
	"path"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
)

// Action represents a controlled operation.
type Action string

const (
	ActionCompose  Action = "compose"
	ActionValidate Action = "validate"
	ActionPublish  Action = "publish"
	ActionRead     Action = "read"
	ActionDelete   Action = "delete"
)

// Effect is the policy decision: allow or deny.
type Effect string

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

// SubjectAttributes describes the entity requesting access.
type SubjectAttributes struct {
	UserID   string            `json:"user_id,omitempty"`
	Role     string            `json:"role,omitempty"`
	Team     string            `json:"team,omitempty"`
	Env      string            `json:"env,omitempty"`
	Groups   []string          `json:"groups,omitempty"`
	Claims   map[string]string `json:"claims,omitempty"`
}

// ResourcePattern describes the target of an access request.
type ResourcePattern struct {
	Type      string `json:"type"` // "composition", "primitive"
	IDPattern string `json:"id_pattern"`
	Kind      string `json:"kind,omitempty"`
}

// ABACRule defines a single access control rule.
type ABACRule struct {
	ID          string            `json:"id"`
	Description string            `json:"description,omitempty"`
	Effect      Effect            `json:"effect"`
	Subjects    SubjectMatcher    `json:"subjects"`
	Actions     []Action          `json:"actions"`
	Resources   []ResourcePattern `json:"resources"`
	Conditions  []ABACCondition   `json:"conditions,omitempty"`
	Priority    int               `json:"priority,omitempty"`
}

// SubjectMatcher defines criteria for matching subjects.
type SubjectMatcher struct {
	Roles  []string `json:"roles,omitempty"`
	Teams  []string `json:"teams,omitempty"`
	Envs   []string `json:"envs,omitempty"`
	Groups []string `json:"groups,omitempty"`
}

// ABACCondition is an additional constraint on an ABAC rule.
type ABACCondition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"` // "equals", "not_equals", "in", "not_in", "matches"
	Value    interface{} `json:"value"`
}

// ABACPolicy is a named collection of ABAC rules loaded from *.plpolicy.json.
type ABACPolicy struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Rules       []ABACRule `json:"rules"`
	Enabled     bool       `json:"enabled"`
	Version     string     `json:"version,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// AccessRequest encapsulates a request to perform an action.
type AccessRequest struct {
	Subject  SubjectAttributes `json:"subject"`
	Action   Action            `json:"action"`
	Resource ResourcePattern   `json:"resource"`
}

// AccessDecision is the result of evaluating an access request.
type AccessDecision struct {
	Allowed     bool         `json:"allowed"`
	Reason      string       `json:"reason,omitempty"`
	MatchedRule string       `json:"matched_rule,omitempty"`
	PolicyID    string       `json:"policy_id,omitempty"`
	AuditEntry  *AuditEntry  `json:"audit_entry,omitempty"`
	EvalTime    time.Duration `json:"eval_time_ns"`
}

// AuditEntry logs an access decision for compliance.
type AuditEntry struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Subject   string    `json:"subject"`
	Action    Action    `json:"action"`
	Resource  string    `json:"resource"`
	Decision  string    `json:"decision"` // "allowed" or "denied"
	Reason    string    `json:"reason,omitempty"`
	PolicyID  string    `json:"policy_id,omitempty"`
	RuleID    string    `json:"rule_id,omitempty"`
}

// Engine evaluates ABAC policies for access control decisions.
type Engine struct {
	mu       sync.RWMutex
	policies map[string]*ABACPolicy
	audit    []AuditEntry
	maxAudit int
}

// NewEngine creates a new ABAC engine.
func NewEngine() *Engine {
	return &Engine{
		policies: make(map[string]*ABACPolicy),
		maxAudit: 10000,
	}
}

// AddPolicy registers an ABAC policy.
func (e *Engine) AddPolicy(p *ABACPolicy) error {
	if p.ID == "" {
		return fmt.Errorf("policy ID is required")
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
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
func (e *Engine) GetPolicy(id string) (*ABACPolicy, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	p, ok := e.policies[id]
	return p, ok
}

// ListPolicies returns all registered policies.
func (e *Engine) ListPolicies() []*ABACPolicy {
	e.mu.RLock()
	defer e.mu.RUnlock()
	result := make([]*ABACPolicy, 0, len(e.policies))
	for _, p := range e.policies {
		result = append(result, p)
	}
	return result
}

// Evaluate checks an access request against all enabled policies.
// Default-deny: if no rule explicitly allows, access is denied.
func (e *Engine) Evaluate(req AccessRequest) *AccessDecision {
	start := time.Now()

	e.mu.RLock()
	policies := make([]*ABACPolicy, 0)
	for _, p := range e.policies {
		if p.Enabled {
			policies = append(policies, p)
		}
	}
	e.mu.RUnlock()

	decision := &AccessDecision{
		Allowed: false,
		Reason:  "no matching allow rule found (default deny)",
	}

	for _, pol := range policies {
		for _, rule := range pol.Rules {
			if !matchesAction(rule.Actions, req.Action) {
				continue
			}
			if !matchesSubject(rule.Subjects, req.Subject) {
				continue
			}
			if !matchesResource(rule.Resources, req.Resource) {
				continue
			}
			if !matchesConditions(rule.Conditions, req) {
				continue
			}

			if rule.Effect == EffectDeny {
				decision.Allowed = false
				decision.Reason = rule.Description
				decision.MatchedRule = rule.ID
				decision.PolicyID = pol.ID
				decision.EvalTime = time.Since(start)
				e.recordAudit(req, decision)
				return decision
			}

			if rule.Effect == EffectAllow {
				decision.Allowed = true
				decision.Reason = rule.Description
				decision.MatchedRule = rule.ID
				decision.PolicyID = pol.ID
			}
		}
	}

	decision.EvalTime = time.Since(start)
	e.recordAudit(req, decision)
	return decision
}

// Simulate runs evaluation without recording to audit log.
func (e *Engine) Simulate(req AccessRequest) *AccessDecision {
	start := time.Now()

	e.mu.RLock()
	policies := make([]*ABACPolicy, 0)
	for _, p := range e.policies {
		if p.Enabled {
			policies = append(policies, p)
		}
	}
	e.mu.RUnlock()

	decision := &AccessDecision{
		Allowed: false,
		Reason:  "no matching allow rule found (default deny)",
	}

	for _, pol := range policies {
		for _, rule := range pol.Rules {
			if !matchesAction(rule.Actions, req.Action) {
				continue
			}
			if !matchesSubject(rule.Subjects, req.Subject) {
				continue
			}
			if !matchesResource(rule.Resources, req.Resource) {
				continue
			}

			if rule.Effect == EffectDeny {
				decision.Allowed = false
				decision.Reason = rule.Description
				decision.MatchedRule = rule.ID
				decision.PolicyID = pol.ID
				decision.EvalTime = time.Since(start)
				return decision
			}

			if rule.Effect == EffectAllow {
				decision.Allowed = true
				decision.Reason = rule.Description
				decision.MatchedRule = rule.ID
				decision.PolicyID = pol.ID
			}
		}
	}

	decision.EvalTime = time.Since(start)
	return decision
}

// EvaluateComposition checks ABAC policies for all primitives in a composition.
func (e *Engine) EvaluateComposition(tree *compose.CompositionTree, subject SubjectAttributes, action Action) []*AccessDecision {
	var decisions []*AccessDecision

	primitiveIDs := collectPrimitiveIDs(tree)
	for _, id := range primitiveIDs {
		req := AccessRequest{
			Subject: subject,
			Action:  action,
			Resource: ResourcePattern{
				Type:      "primitive",
				IDPattern: id,
			},
		}
		decisions = append(decisions, e.Evaluate(req))
	}

	return decisions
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

// ExtractJWTClaims extracts subject attributes from JWT claims map.
func ExtractJWTClaims(claims map[string]interface{}) SubjectAttributes {
	attrs := SubjectAttributes{
		Claims: make(map[string]string),
	}

	if sub, ok := claims["sub"].(string); ok {
		attrs.UserID = sub
	}
	if role, ok := claims["role"].(string); ok {
		attrs.Role = role
	}
	if team, ok := claims["team"].(string); ok {
		attrs.Team = team
	}
	if env, ok := claims["env"].(string); ok {
		attrs.Env = env
	}
	if groups, ok := claims["groups"].([]interface{}); ok {
		for _, g := range groups {
			if gs, ok := g.(string); ok {
				attrs.Groups = append(attrs.Groups, gs)
			}
		}
	}

	for k, v := range claims {
		if s, ok := v.(string); ok {
			attrs.Claims[k] = s
		}
	}

	return attrs
}

// LoadPolicy loads an ABAC policy from JSON data.
func LoadPolicy(data []byte) (*ABACPolicy, error) {
	var p ABACPolicy
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("invalid ABAC policy: %w", err)
	}
	if p.ID == "" {
		return nil, fmt.Errorf("policy missing ID")
	}
	return &p, nil
}

func (e *Engine) recordAudit(req AccessRequest, decision *AccessDecision) {
	entry := AuditEntry{
		ID:        fmt.Sprintf("audit_%d", time.Now().UnixNano()),
		Timestamp: time.Now().UTC(),
		Subject:   req.Subject.UserID,
		Action:    req.Action,
		Resource:  req.Resource.IDPattern,
		PolicyID:  decision.PolicyID,
		RuleID:    decision.MatchedRule,
	}
	if decision.Allowed {
		entry.Decision = "allowed"
	} else {
		entry.Decision = "denied"
		entry.Reason = decision.Reason
	}
	decision.AuditEntry = &entry

	e.mu.Lock()
	e.audit = append(e.audit, entry)
	if len(e.audit) > e.maxAudit {
		e.audit = e.audit[len(e.audit)-e.maxAudit:]
	}
	e.mu.Unlock()
}

func matchesAction(actions []Action, target Action) bool {
	for _, a := range actions {
		if a == target {
			return true
		}
	}
	return false
}

func matchesSubject(matcher SubjectMatcher, subject SubjectAttributes) bool {
	if len(matcher.Roles) > 0 && !containsString(matcher.Roles, subject.Role) {
		return false
	}
	if len(matcher.Teams) > 0 && !containsString(matcher.Teams, subject.Team) {
		return false
	}
	if len(matcher.Envs) > 0 && !containsString(matcher.Envs, subject.Env) {
		return false
	}
	if len(matcher.Groups) > 0 && !hasOverlap(matcher.Groups, subject.Groups) {
		return false
	}
	return true
}

func matchesResource(patterns []ResourcePattern, target ResourcePattern) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, p := range patterns {
		if p.Type != "" && p.Type != target.Type {
			continue
		}
		if p.IDPattern != "" {
			matched, _ := path.Match(p.IDPattern, target.IDPattern)
			if !matched {
				continue
			}
		}
		return true
	}
	return false
}

func matchesConditions(conditions []ABACCondition, req AccessRequest) bool {
	for _, cond := range conditions {
		if !matchCondition(cond, req) {
			return false
		}
	}
	return true
}

func matchCondition(cond ABACCondition, req AccessRequest) bool {
	fieldValue := resolveABACField(cond.Field, req)

	switch cond.Operator {
	case "equals":
		return fmt.Sprintf("%v", fieldValue) == fmt.Sprintf("%v", cond.Value)
	case "not_equals":
		return fmt.Sprintf("%v", fieldValue) != fmt.Sprintf("%v", cond.Value)
	case "matches":
		if pattern, ok := cond.Value.(string); ok {
			matched, _ := path.Match(pattern, fmt.Sprintf("%v", fieldValue))
			return matched
		}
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
	}
	return true
}

func resolveABACField(field string, req AccessRequest) interface{} {
	switch field {
	case "subject.role":
		return req.Subject.Role
	case "subject.team":
		return req.Subject.Team
	case "subject.env":
		return req.Subject.Env
	case "subject.user_id":
		return req.Subject.UserID
	case "resource.type":
		return req.Resource.Type
	case "resource.id":
		return req.Resource.IDPattern
	case "action":
		return string(req.Action)
	default:
		if req.Subject.Claims != nil {
			if v, ok := req.Subject.Claims[field]; ok {
				return v
			}
		}
		return ""
	}
}

func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func hasOverlap(a, b []string) bool {
	set := make(map[string]bool)
	for _, s := range a {
		set[s] = true
	}
	for _, s := range b {
		if set[s] {
			return true
		}
	}
	return false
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
