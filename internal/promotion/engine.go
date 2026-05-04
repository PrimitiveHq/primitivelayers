// Package promotion implements multi-environment composition promotion with
// approval workflows, pre-promotion validation, and audit trails.
package promotion

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

// EnvironmentName is a named deployment environment.
type EnvironmentName string

const (
	EnvDev     EnvironmentName = "dev"
	EnvStaging EnvironmentName = "staging"
	EnvProd    EnvironmentName = "production"
)

// Environment defines configuration for a deployment environment.
type Environment struct {
	Name              EnvironmentName    `json:"name"`
	Description       string             `json:"description,omitempty"`
	RequiredPolicies  []string           `json:"required_policies,omitempty"`
	VersionConstraint string             `json:"version_constraint,omitempty"`
	RequiresApproval  bool               `json:"requires_approval"`
	AllowedApprovers  []string           `json:"allowed_approvers,omitempty"`
	PromotionRules    []PromotionRule    `json:"promotion_rules,omitempty"`
}

// PromotionRule defines a constraint that must be satisfied for promotion.
type PromotionRule struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Type        string `json:"type"` // "policy_pass", "no_deprecated", "tests_pass", "approval"
	Required    bool   `json:"required"`
}

// EnvironmentConfig holds all environment definitions from *.plenv.json.
type EnvironmentConfig struct {
	Environments []Environment `json:"environments"`
	PromotionOrder []EnvironmentName `json:"promotion_order"`
}

// PromotionRequest is a request to promote a composition to a target environment.
type PromotionRequest struct {
	CompositionID string          `json:"composition_id"`
	TargetEnv     EnvironmentName `json:"target_env"`
	Approver      string          `json:"approver,omitempty"`
	Approved      bool            `json:"approved"`
	Comment       string          `json:"comment,omitempty"`
}

// PromotionResult is the outcome of a promotion attempt.
type PromotionResult struct {
	Success       bool              `json:"success"`
	CompositionID string            `json:"composition_id"`
	FromEnv       EnvironmentName   `json:"from_env"`
	ToEnv         EnvironmentName   `json:"to_env"`
	Checks        []PromotionCheck  `json:"checks"`
	Timestamp     time.Time         `json:"timestamp"`
	Approver      string            `json:"approver,omitempty"`
	Error         string            `json:"error,omitempty"`
}

// PromotionCheck is the result of a single pre-promotion validation.
type PromotionCheck struct {
	RuleID      string `json:"rule_id"`
	Description string `json:"description"`
	Passed      bool   `json:"passed"`
	Message     string `json:"message,omitempty"`
	Required    bool   `json:"required"`
}

// PromotionHistoryEntry records a promotion event.
type PromotionHistoryEntry struct {
	ID            string          `json:"id"`
	CompositionID string          `json:"composition_id"`
	FromEnv       EnvironmentName `json:"from_env"`
	ToEnv         EnvironmentName `json:"to_env"`
	Timestamp     time.Time       `json:"timestamp"`
	Approver      string          `json:"approver,omitempty"`
	Status        string          `json:"status"` // "promoted", "rolled_back", "failed"
	Comment       string          `json:"comment,omitempty"`
	Checks        []PromotionCheck `json:"checks,omitempty"`
	SnapshotID    string          `json:"snapshot_id,omitempty"`
}

// Engine manages environment promotions.
type Engine struct {
	mu             sync.RWMutex
	environments   map[EnvironmentName]*Environment
	promotionOrder []EnvironmentName
	compositions   map[string]EnvironmentName // compositionID -> current env
	history        []PromotionHistoryEntry
	validators     []PromotionValidator
}

// PromotionValidator is a function that validates whether promotion should proceed.
type PromotionValidator func(compositionID string, targetEnv EnvironmentName) *PromotionCheck

// NewEngine creates a new promotion engine.
func NewEngine() *Engine {
	return &Engine{
		environments: make(map[EnvironmentName]*Environment),
		compositions: make(map[string]EnvironmentName),
		promotionOrder: []EnvironmentName{EnvDev, EnvStaging, EnvProd},
	}
}

// LoadConfig loads environment configuration from a file.
func LoadConfig(path string) (*EnvironmentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}
	var config EnvironmentConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("invalid environment config: %w", err)
	}
	return &config, nil
}

// Configure applies an environment configuration to the engine.
func (e *Engine) Configure(config *EnvironmentConfig) {
	e.mu.Lock()
	defer e.mu.Unlock()

	for i := range config.Environments {
		env := &config.Environments[i]
		e.environments[env.Name] = env
	}
	if len(config.PromotionOrder) > 0 {
		e.promotionOrder = config.PromotionOrder
	}
}

// AddEnvironment registers a new environment.
func (e *Engine) AddEnvironment(env *Environment) error {
	if env.Name == "" {
		return fmt.Errorf("environment name is required")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.environments[env.Name] = env
	return nil
}

// GetEnvironment returns an environment by name.
func (e *Engine) GetEnvironment(name EnvironmentName) (*Environment, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	env, ok := e.environments[name]
	return env, ok
}

// ListEnvironments returns all configured environments.
func (e *Engine) ListEnvironments() []*Environment {
	e.mu.RLock()
	defer e.mu.RUnlock()
	result := make([]*Environment, 0, len(e.environments))
	for _, env := range e.environments {
		result = append(result, env)
	}
	return result
}

// GetCompositionEnv returns the current environment of a composition.
func (e *Engine) GetCompositionEnv(compositionID string) EnvironmentName {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if env, ok := e.compositions[compositionID]; ok {
		return env
	}
	return EnvDev
}

// SetCompositionEnv assigns a composition to an environment.
func (e *Engine) SetCompositionEnv(compositionID string, env EnvironmentName) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.compositions[compositionID] = env
}

// AddValidator registers a custom promotion validator.
func (e *Engine) AddValidator(v PromotionValidator) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.validators = append(e.validators, v)
}

// Promote attempts to promote a composition to the target environment.
func (e *Engine) Promote(req PromotionRequest) *PromotionResult {
	e.mu.RLock()
	targetEnv, ok := e.environments[req.TargetEnv]
	currentEnv := e.compositions[req.CompositionID]
	e.mu.RUnlock()

	if currentEnv == "" {
		currentEnv = EnvDev
	}

	result := &PromotionResult{
		CompositionID: req.CompositionID,
		FromEnv:       currentEnv,
		ToEnv:         req.TargetEnv,
		Timestamp:     time.Now().UTC(),
		Approver:      req.Approver,
	}

	if !ok {
		result.Error = fmt.Sprintf("unknown environment: %s", req.TargetEnv)
		e.recordHistory(result, "failed")
		return result
	}

	// Validate promotion order
	if !e.isValidPromotion(currentEnv, req.TargetEnv) {
		result.Error = fmt.Sprintf("cannot promote from %s to %s (must follow order: %v)",
			currentEnv, req.TargetEnv, e.promotionOrder)
		e.recordHistory(result, "failed")
		return result
	}

	// Check approval requirement
	if targetEnv.RequiresApproval {
		if !req.Approved {
			result.Error = "promotion to " + string(req.TargetEnv) + " requires approval (use --approve)"
			e.recordHistory(result, "failed")
			return result
		}
		if req.Approver == "" {
			result.Error = "approver identity required for promotion"
			e.recordHistory(result, "failed")
			return result
		}
		if len(targetEnv.AllowedApprovers) > 0 && !containsString(targetEnv.AllowedApprovers, req.Approver) {
			result.Error = fmt.Sprintf("approver %q is not in the allowed approvers list", req.Approver)
			e.recordHistory(result, "failed")
			return result
		}
	}

	// Run promotion rules
	allPassed := true
	for _, rule := range targetEnv.PromotionRules {
		check := e.evaluateRule(rule, req.CompositionID)
		result.Checks = append(result.Checks, check)
		if rule.Required && !check.Passed {
			allPassed = false
		}
	}

	// Run custom validators
	e.mu.RLock()
	validators := make([]PromotionValidator, len(e.validators))
	copy(validators, e.validators)
	e.mu.RUnlock()

	for _, v := range validators {
		check := v(req.CompositionID, req.TargetEnv)
		if check != nil {
			result.Checks = append(result.Checks, *check)
			if check.Required && !check.Passed {
				allPassed = false
			}
		}
	}

	if !allPassed {
		result.Error = "pre-promotion checks failed"
		e.recordHistory(result, "failed")
		return result
	}

	// Promote
	e.mu.Lock()
	e.compositions[req.CompositionID] = req.TargetEnv
	e.mu.Unlock()

	result.Success = true
	e.recordHistory(result, "promoted")
	return result
}

// Rollback moves a composition back to its previous environment.
func (e *Engine) Rollback(compositionID string) *PromotionResult {
	e.mu.RLock()
	currentEnv := e.compositions[compositionID]
	e.mu.RUnlock()

	if currentEnv == "" || currentEnv == EnvDev {
		return &PromotionResult{
			CompositionID: compositionID,
			Error:         "composition is already in dev (nothing to rollback)",
		}
	}

	// Find previous environment in order
	prevEnv := EnvDev
	for i, env := range e.promotionOrder {
		if env == currentEnv && i > 0 {
			prevEnv = e.promotionOrder[i-1]
			break
		}
	}

	e.mu.Lock()
	e.compositions[compositionID] = prevEnv
	e.mu.Unlock()

	result := &PromotionResult{
		Success:       true,
		CompositionID: compositionID,
		FromEnv:       currentEnv,
		ToEnv:         prevEnv,
		Timestamp:     time.Now().UTC(),
	}
	e.recordHistory(result, "rolled_back")
	return result
}

// History returns promotion history, optionally filtered by composition.
func (e *Engine) History(compositionID string, limit int) []PromotionHistoryEntry {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var result []PromotionHistoryEntry
	for _, entry := range e.history {
		if compositionID == "" || entry.CompositionID == compositionID {
			result = append(result, entry)
		}
	}

	// Most recent first
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.After(result[j].Timestamp)
	})

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}

	return result
}

func (e *Engine) isValidPromotion(from, to EnvironmentName) bool {
	fromIdx := -1
	toIdx := -1
	for i, env := range e.promotionOrder {
		if env == from {
			fromIdx = i
		}
		if env == to {
			toIdx = i
		}
	}
	return fromIdx >= 0 && toIdx >= 0 && toIdx == fromIdx+1
}

func (e *Engine) evaluateRule(rule PromotionRule, compositionID string) PromotionCheck {
	check := PromotionCheck{
		RuleID:      rule.ID,
		Description: rule.Description,
		Required:    rule.Required,
		Passed:      true,
	}

	switch rule.Type {
	case "policy_pass":
		check.Message = "Policy validation passed (simulated)"
	case "no_deprecated":
		check.Message = "No deprecated primitives found (simulated)"
	case "tests_pass":
		check.Message = "All tests passed (simulated)"
	case "approval":
		check.Message = "Approval check delegated to promotion request"
	default:
		check.Message = fmt.Sprintf("Unknown rule type: %s", rule.Type)
		check.Passed = false
	}

	return check
}

func (e *Engine) recordHistory(result *PromotionResult, status string) {
	entry := PromotionHistoryEntry{
		ID:            fmt.Sprintf("promo_%d", time.Now().UnixNano()),
		CompositionID: result.CompositionID,
		FromEnv:       result.FromEnv,
		ToEnv:         result.ToEnv,
		Timestamp:     result.Timestamp,
		Approver:      result.Approver,
		Status:        status,
		Checks:        result.Checks,
	}

	e.mu.Lock()
	e.history = append(e.history, entry)
	e.mu.Unlock()
}

func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
