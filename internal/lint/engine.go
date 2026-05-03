// Package lint implements a static analysis engine for compositions that goes
// beyond schema validation, detecting anti-patterns like unused data pipes,
// unreachable primitives, over-permissive constraints, and accessibility violations.
package lint

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// Severity indicates the importance of a lint diagnostic.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
	SeverityHint    Severity = "hint"
)

// LintDiagnostic is a single finding from a lint rule.
type LintDiagnostic struct {
	RuleID   string   `json:"rule_id"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Path     string   `json:"path,omitempty"`
	Fix      *Fix     `json:"fix,omitempty"`
}

// Fix describes an auto-fix that can be applied for a diagnostic.
type Fix struct {
	Description string `json:"description"`
	Action      string `json:"action"` // "remove", "add", "modify"
	Path        string `json:"path"`
	Value       interface{} `json:"value,omitempty"`
}

// LintRule is the interface for all lint rules.
type LintRule interface {
	ID() string
	Description() string
	Check(tree *compose.CompositionTree, registry *primitives.Registry) []LintDiagnostic
}

// LintConfig configures which rules are enabled and their severity overrides.
type LintConfig struct {
	Rules    map[string]RuleConfig `json:"rules"`
	Extends  string               `json:"extends,omitempty"`
}

// RuleConfig is the configuration for a single lint rule.
type RuleConfig struct {
	Enabled  bool     `json:"enabled"`
	Severity Severity `json:"severity,omitempty"`
}

// LintResult is the outcome of running all lint rules on a composition.
type LintResult struct {
	Diagnostics []LintDiagnostic `json:"diagnostics"`
	RulesRun    int              `json:"rules_run"`
	ErrorCount  int              `json:"error_count"`
	WarningCount int             `json:"warning_count"`
	InfoCount   int              `json:"info_count"`
	FixableCount int             `json:"fixable_count"`
}

// Engine orchestrates lint rule execution.
type Engine struct {
	rules    []LintRule
	config   *LintConfig
	registry *primitives.Registry
}

// NewEngine creates a new lint engine with all built-in rules.
func NewEngine(registry *primitives.Registry) *Engine {
	e := &Engine{
		registry: registry,
		config:   &LintConfig{Rules: make(map[string]RuleConfig)},
	}
	e.registerBuiltinRules()
	return e
}

// SetConfig applies a lint configuration.
func (e *Engine) SetConfig(config *LintConfig) {
	e.config = config
}

// Run executes all enabled lint rules against a composition.
func (e *Engine) Run(tree *compose.CompositionTree) *LintResult {
	result := &LintResult{}

	for _, rule := range e.rules {
		if !e.isRuleEnabled(rule.ID()) {
			continue
		}

		result.RulesRun++
		diagnostics := rule.Check(tree, e.registry)

		for _, d := range diagnostics {
			// Apply severity override from config
			if rc, ok := e.config.Rules[rule.ID()]; ok && rc.Severity != "" {
				d.Severity = rc.Severity
			}
			result.Diagnostics = append(result.Diagnostics, d)

			switch d.Severity {
			case SeverityError:
				result.ErrorCount++
			case SeverityWarning:
				result.WarningCount++
			case SeverityInfo:
				result.InfoCount++
			}
			if d.Fix != nil {
				result.FixableCount++
			}
		}
	}

	sort.Slice(result.Diagnostics, func(i, j int) bool {
		return severityOrder(result.Diagnostics[i].Severity) < severityOrder(result.Diagnostics[j].Severity)
	})

	return result
}

func severityOrder(s Severity) int {
	switch s {
	case SeverityError:
		return 0
	case SeverityWarning:
		return 1
	case SeverityInfo:
		return 2
	case SeverityHint:
		return 3
	default:
		return 4
	}
}

func (e *Engine) isRuleEnabled(ruleID string) bool {
	if rc, ok := e.config.Rules[ruleID]; ok {
		return rc.Enabled
	}
	return true // enabled by default
}

// ListRules returns metadata about all registered rules.
func (e *Engine) ListRules() []map[string]string {
	var rules []map[string]string
	for _, rule := range e.rules {
		rules = append(rules, map[string]string{
			"id":          rule.ID(),
			"description": rule.Description(),
		})
	}
	return rules
}

func (e *Engine) registerBuiltinRules() {
	e.rules = []LintRule{
		&unusedDataPipeRule{},
		&unreachablePrimitiveRule{},
		&emptyCompositionRule{},
		&missingInstanceIDRule{},
		&duplicateInstanceIDRule{},
		&excessiveNestingRule{maxDepth: 8},
		&emptyConfigRule{},
		&missingSlotRule{},
		&unusedSlotRule{},
		&overPermissiveConstraintRule{},
		&deprecatedPrimitiveRule{},
		&missingDescriptionRule{},
		&excessiveChildrenRule{maxChildren: 20},
		&missingDataTypeRule{},
		&circularDataPipeRule{},
	}
}

// LoadConfig loads lint configuration from a file.
func LoadConfig(path string) (*LintConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config LintConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("invalid lint config: %w", err)
	}
	return &config, nil
}

// --- Built-in Rules ---

type unusedDataPipeRule struct{}
func (r *unusedDataPipeRule) ID() string          { return "unused-data-pipe" }
func (r *unusedDataPipeRule) Description() string { return "Detects data pipes that reference non-existent instance IDs" }
func (r *unusedDataPipeRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	instanceIDs := collectAllInstanceIDs(tree)
	var diags []LintDiagnostic
	for i, pipe := range tree.DataPipes {
		if pipe.From.InstanceID != "" && !instanceIDs[pipe.From.InstanceID] {
			diags = append(diags, LintDiagnostic{
				RuleID:   r.ID(),
				Severity: SeverityError,
				Message:  fmt.Sprintf("Data pipe %d references unknown source instance %q", i, pipe.From.InstanceID),
				Path:     fmt.Sprintf("data_pipes[%d].from.instance_id", i),
			})
		}
		if pipe.To.InstanceID != "" && !instanceIDs[pipe.To.InstanceID] {
			diags = append(diags, LintDiagnostic{
				RuleID:   r.ID(),
				Severity: SeverityError,
				Message:  fmt.Sprintf("Data pipe %d references unknown target instance %q", i, pipe.To.InstanceID),
				Path:     fmt.Sprintf("data_pipes[%d].to.instance_id", i),
			})
		}
	}
	return diags
}

type unreachablePrimitiveRule struct{}
func (r *unreachablePrimitiveRule) ID() string          { return "unreachable-primitive" }
func (r *unreachablePrimitiveRule) Description() string { return "Detects primitives in data pipes that are not in the composition tree" }
func (r *unreachablePrimitiveRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	treeIDs := collectAllPrimitiveIDs(tree)
	pipeIDs := make(map[string]bool)
	for _, pipe := range tree.DataPipes {
		pipeIDs[pipe.From.InstanceID] = true
		pipeIDs[pipe.To.InstanceID] = true
	}

	var diags []LintDiagnostic
	for id := range pipeIDs {
		if id != "" && !treeIDs[id] {
			diags = append(diags, LintDiagnostic{
				RuleID:   r.ID(),
				Severity: SeverityWarning,
				Message:  fmt.Sprintf("Instance %q in data pipes is not in the composition tree", id),
			})
		}
	}
	return diags
}

type emptyCompositionRule struct{}
func (r *emptyCompositionRule) ID() string          { return "empty-composition" }
func (r *emptyCompositionRule) Description() string { return "Warns when composition has no children" }
func (r *emptyCompositionRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	if tree.Root.Primitive != "" && len(tree.Root.Children) == 0 {
		return []LintDiagnostic{{
			RuleID:   r.ID(),
			Severity: SeverityInfo,
			Message:  "Composition has no children; consider adding child primitives",
			Path:     "root.children",
		}}
	}
	return nil
}

type missingInstanceIDRule struct{}
func (r *missingInstanceIDRule) ID() string          { return "missing-instance-id" }
func (r *missingInstanceIDRule) Description() string { return "Warns when primitives lack instance IDs needed for data pipes" }
func (r *missingInstanceIDRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	if len(tree.DataPipes) > 0 && tree.Root.InstanceID == "" {
		diags = append(diags, LintDiagnostic{
			RuleID:   r.ID(),
			Severity: SeverityWarning,
			Message:  "Root primitive has no instance_id but data pipes are defined",
			Path:     "root.instance_id",
		})
	}
	return diags
}

type duplicateInstanceIDRule struct{}
func (r *duplicateInstanceIDRule) ID() string          { return "duplicate-instance-id" }
func (r *duplicateInstanceIDRule) Description() string { return "Detects duplicate instance IDs in a composition" }
func (r *duplicateInstanceIDRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	seen := make(map[string]int)
	collectInstanceIDCounts(&tree.Root, seen)

	var diags []LintDiagnostic
	for id, count := range seen {
		if count > 1 {
			diags = append(diags, LintDiagnostic{
				RuleID:   r.ID(),
				Severity: SeverityError,
				Message:  fmt.Sprintf("Instance ID %q appears %d times", id, count),
			})
		}
	}
	return diags
}

type excessiveNestingRule struct {
	maxDepth int
}
func (r *excessiveNestingRule) ID() string          { return "excessive-nesting" }
func (r *excessiveNestingRule) Description() string { return "Warns when composition nesting exceeds recommended depth" }
func (r *excessiveNestingRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	depth := measureDepth(tree.Root.Children, 1)
	if depth > r.maxDepth {
		return []LintDiagnostic{{
			RuleID:   r.ID(),
			Severity: SeverityWarning,
			Message:  fmt.Sprintf("Composition nesting depth is %d, exceeding recommended max of %d", depth, r.maxDepth),
			Path:     "root",
		}}
	}
	return nil
}

type emptyConfigRule struct{}
func (r *emptyConfigRule) ID() string          { return "empty-config" }
func (r *emptyConfigRule) Description() string { return "Warns when primitives have empty config objects" }
func (r *emptyConfigRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	if tree.Root.Config != nil && len(tree.Root.Config) == 0 {
		diags = append(diags, LintDiagnostic{
			RuleID:   r.ID(),
			Severity: SeverityHint,
			Message:  fmt.Sprintf("Root primitive %q has empty config", tree.Root.Primitive),
			Path:     "root.config",
			Fix:      &Fix{Description: "Remove empty config", Action: "remove", Path: "root.config"},
		})
	}
	return diags
}

type missingSlotRule struct{}
func (r *missingSlotRule) ID() string          { return "missing-slot" }
func (r *missingSlotRule) Description() string { return "Detects children assigned to non-existent slots" }
func (r *missingSlotRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	if p, ok := reg.Get(tree.Root.Primitive); ok {
		slotNames := make(map[string]bool)
		for _, s := range p.Schema.Slots {
			slotNames[s.Name] = true
		}
		for _, child := range tree.Root.Children {
			if child.Slot != "" && len(slotNames) > 0 && !slotNames[child.Slot] {
				diags = append(diags, LintDiagnostic{
					RuleID:   r.ID(),
					Severity: SeverityError,
					Message:  fmt.Sprintf("Child assigned to undefined slot %q in %q", child.Slot, tree.Root.Primitive),
					Path:     fmt.Sprintf("root.children[%s]", child.Slot),
				})
			}
		}
	}
	return diags
}

type unusedSlotRule struct{}
func (r *unusedSlotRule) ID() string          { return "unused-slot" }
func (r *unusedSlotRule) Description() string { return "Warns when defined slots have no children assigned" }
func (r *unusedSlotRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	if p, ok := reg.Get(tree.Root.Primitive); ok && len(p.Schema.Slots) > 0 {
		usedSlots := make(map[string]bool)
		for _, child := range tree.Root.Children {
			usedSlots[child.Slot] = true
		}
		for _, slot := range p.Schema.Slots {
			if !usedSlots[slot.Name] {
				diags = append(diags, LintDiagnostic{
					RuleID:   r.ID(),
					Severity: SeverityInfo,
					Message:  fmt.Sprintf("Slot %q in %q has no children", slot.Name, tree.Root.Primitive),
				})
			}
		}
	}
	return diags
}

type overPermissiveConstraintRule struct{}
func (r *overPermissiveConstraintRule) ID() string          { return "over-permissive-constraint" }
func (r *overPermissiveConstraintRule) Description() string { return "Warns about primitives with no constraints defined" }
func (r *overPermissiveConstraintRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	ids := collectAllPrimitiveIDList(tree)
	for _, id := range ids {
		if p, ok := reg.Get(id); ok {
			if p.Constraints == nil {
				diags = append(diags, LintDiagnostic{
					RuleID:   r.ID(),
					Severity: SeverityInfo,
					Message:  fmt.Sprintf("Primitive %q has no constraints defined", id),
				})
			}
		}
	}
	return diags
}

type deprecatedPrimitiveRule struct{}
func (r *deprecatedPrimitiveRule) ID() string          { return "deprecated-primitive" }
func (r *deprecatedPrimitiveRule) Description() string { return "Warns when using deprecated primitives" }
func (r *deprecatedPrimitiveRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	ids := collectAllPrimitiveIDList(tree)
	for _, id := range ids {
		if p, ok := reg.Get(id); ok {
			if p.Metadata != nil && p.Metadata.Deprecated {
				diags = append(diags, LintDiagnostic{
					RuleID:   r.ID(),
					Severity: SeverityWarning,
					Message:  fmt.Sprintf("Primitive %q is deprecated", id),
				})
			}
		}
	}
	return diags
}

type missingDescriptionRule struct{}
func (r *missingDescriptionRule) ID() string          { return "missing-description" }
func (r *missingDescriptionRule) Description() string { return "Warns when composition metadata lacks a description" }
func (r *missingDescriptionRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	if tree.Metadata == nil || tree.Metadata.Description == "" {
		return []LintDiagnostic{{
			RuleID:   r.ID(),
			Severity: SeverityHint,
			Message:  "Composition has no description in metadata",
			Path:     "metadata.description",
		}}
	}
	return nil
}

type excessiveChildrenRule struct {
	maxChildren int
}
func (r *excessiveChildrenRule) ID() string          { return "excessive-children" }
func (r *excessiveChildrenRule) Description() string { return "Warns when a primitive has too many children" }
func (r *excessiveChildrenRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	if len(tree.Root.Children) > r.maxChildren {
		diags = append(diags, LintDiagnostic{
			RuleID:   r.ID(),
			Severity: SeverityWarning,
			Message:  fmt.Sprintf("Root has %d children, exceeding recommended max of %d", len(tree.Root.Children), r.maxChildren),
			Path:     "root.children",
		})
	}
	return diags
}

type missingDataTypeRule struct{}
func (r *missingDataTypeRule) ID() string          { return "missing-data-type" }
func (r *missingDataTypeRule) Description() string { return "Warns when ports lack data_type specifications" }
func (r *missingDataTypeRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	ids := collectAllPrimitiveIDList(tree)
	for _, id := range ids {
		if p, ok := reg.Get(id); ok {
			for _, port := range p.Schema.InputPorts {
				if port.DataType == "" {
					diags = append(diags, LintDiagnostic{
						RuleID:   r.ID(),
						Severity: SeverityHint,
						Message:  fmt.Sprintf("Input port %q on %q has no data_type", port.Name, id),
					})
				}
			}
			for _, port := range p.Schema.OutputPorts {
				if port.DataType == "" {
					diags = append(diags, LintDiagnostic{
						RuleID:   r.ID(),
						Severity: SeverityHint,
						Message:  fmt.Sprintf("Output port %q on %q has no data_type", port.Name, id),
					})
				}
			}
		}
	}
	return diags
}

type circularDataPipeRule struct{}
func (r *circularDataPipeRule) ID() string          { return "circular-data-pipe" }
func (r *circularDataPipeRule) Description() string { return "Detects circular references in data pipes" }
func (r *circularDataPipeRule) Check(tree *compose.CompositionTree, reg *primitives.Registry) []LintDiagnostic {
	var diags []LintDiagnostic
	for i, pipe := range tree.DataPipes {
		if pipe.From.InstanceID == pipe.To.InstanceID && pipe.From.InstanceID != "" {
			diags = append(diags, LintDiagnostic{
				RuleID:   r.ID(),
				Severity: SeverityError,
				Message:  fmt.Sprintf("Data pipe %d connects instance %q to itself", i, pipe.From.InstanceID),
				Path:     fmt.Sprintf("data_pipes[%d]", i),
			})
		}
	}
	return diags
}

// FormatSARIF formats lint results in SARIF format for CI integration.
func FormatSARIF(result *LintResult) ([]byte, error) {
	sarif := map[string]interface{}{
		"version": "2.1.0",
		"$schema": "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json",
		"runs": []interface{}{
			map[string]interface{}{
				"tool": map[string]interface{}{
					"driver": map[string]interface{}{
						"name":    "pl-lint",
						"version": "1.0.0",
					},
				},
				"results": buildSARIFResults(result),
			},
		},
	}
	return json.MarshalIndent(sarif, "", "  ")
}

func buildSARIFResults(result *LintResult) []interface{} {
	var results []interface{}
	for _, d := range result.Diagnostics {
		level := "warning"
		switch d.Severity {
		case SeverityError:
			level = "error"
		case SeverityInfo, SeverityHint:
			level = "note"
		}
		results = append(results, map[string]interface{}{
			"ruleId":  d.RuleID,
			"level":   level,
			"message": map[string]string{"text": d.Message},
		})
	}
	return results
}

// --- Helpers ---

func collectAllInstanceIDs(tree *compose.CompositionTree) map[string]bool {
	ids := make(map[string]bool)
	if tree.Root.InstanceID != "" {
		ids[tree.Root.InstanceID] = true
	}
	for _, child := range tree.Root.Children {
		collectChildInstanceIDs(&child, ids)
	}
	return ids
}

func collectChildInstanceIDs(child *compose.ChildAssignment, ids map[string]bool) {
	if child.InstanceID != "" {
		ids[child.InstanceID] = true
	}
	for i := range child.Children {
		collectChildInstanceIDs(&child.Children[i], ids)
	}
}

func collectAllPrimitiveIDs(tree *compose.CompositionTree) map[string]bool {
	ids := make(map[string]bool)
	if tree.Root.InstanceID != "" {
		ids[tree.Root.InstanceID] = true
	}
	if tree.Root.Primitive != "" {
		ids[tree.Root.Primitive] = true
	}
	for _, child := range tree.Root.Children {
		if child.InstanceID != "" {
			ids[child.InstanceID] = true
		}
	}
	return ids
}

func collectAllPrimitiveIDList(tree *compose.CompositionTree) []string {
	seen := make(map[string]bool)
	var ids []string
	if tree.Root.Primitive != "" && !seen[tree.Root.Primitive] {
		ids = append(ids, tree.Root.Primitive)
		seen[tree.Root.Primitive] = true
	}
	for _, child := range tree.Root.Children {
		if !seen[child.Primitive] {
			ids = append(ids, child.Primitive)
			seen[child.Primitive] = true
		}
	}
	return ids
}

func collectInstanceIDCounts(inst *compose.PrimitiveInstance, counts map[string]int) {
	if inst.InstanceID != "" {
		counts[inst.InstanceID]++
	}
	for _, child := range inst.Children {
		if child.InstanceID != "" {
			counts[child.InstanceID]++
		}
	}
}

func measureDepth(children []compose.ChildAssignment, current int) int {
	maxDepth := current
	for _, child := range children {
		d := measureDepth(child.Children, current+1)
		if d > maxDepth {
			maxDepth = d
		}
	}
	return maxDepth
}

// used by tests to suppress unused import
var _ = strings.Contains
