// Package diff implements structural diffing of composition trees, producing
// add/remove/move/modify operations. It includes a Markdown renderer for
// visual diffs and GitHub PR integration helpers.
package diff

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/primitivelayers/primitivelayers/internal/compose"
)

// OpType identifies the kind of diff operation.
type OpType string

const (
	OpAdd    OpType = "add"
	OpRemove OpType = "remove"
	OpModify OpType = "modify"
	OpMove   OpType = "move"
)

// DiffOp represents a single structural change between two compositions.
type DiffOp struct {
	Type      OpType                 `json:"type"`
	Path      string                 `json:"path"`
	Primitive string                 `json:"primitive,omitempty"`
	OldValue  interface{}            `json:"old_value,omitempty"`
	NewValue  interface{}            `json:"new_value,omitempty"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// DiffResult holds the full result of comparing two compositions.
type DiffResult struct {
	Operations []DiffOp    `json:"operations"`
	Summary    DiffSummary `json:"summary"`
	OldHash    string      `json:"old_hash"`
	NewHash    string      `json:"new_hash"`
}

// DiffSummary provides a high-level overview of the diff.
type DiffSummary struct {
	Additions     int `json:"additions"`
	Removals      int `json:"removals"`
	Modifications int `json:"modifications"`
	Moves         int `json:"moves"`
	TotalChanges  int `json:"total_changes"`
}

// DiffCompositions computes structural differences between two composition trees.
func DiffCompositions(old, new *compose.CompositionTree) *DiffResult {
	result := &DiffResult{
		Operations: make([]DiffOp, 0),
		OldHash:    hashTree(old),
		NewHash:    hashTree(new),
	}

	if result.OldHash == result.NewHash {
		return result
	}

	// Build node maps keyed by path
	oldNodes := make(map[string]*nodeInfo)
	newNodes := make(map[string]*nodeInfo)
	flattenTree(&old.Root, "$.root", oldNodes)
	flattenTree(&new.Root, "$.root", newNodes)

	// Build node maps keyed by instance ID for move detection
	oldByID := make(map[string]*nodeInfo)
	newByID := make(map[string]*nodeInfo)
	for _, n := range oldNodes {
		if n.instanceID != "" {
			oldByID[n.instanceID] = n
		}
	}
	for _, n := range newNodes {
		if n.instanceID != "" {
			newByID[n.instanceID] = n
		}
	}

	movedIDs := make(map[string]bool)

	// Detect removals, modifications, and moves
	for path, oldNode := range oldNodes {
		if newNode, ok := newNodes[path]; ok {
			if oldNode.primitive != newNode.primitive {
				result.Operations = append(result.Operations, DiffOp{
					Type:      OpModify,
					Path:      path,
					Primitive: newNode.primitive,
					OldValue:  oldNode.primitive,
					NewValue:  newNode.primitive,
					Details:   map[string]interface{}{"field": "primitive"},
				})
			} else if !equalConfig(oldNode.config, newNode.config) {
				result.Operations = append(result.Operations, DiffOp{
					Type:      OpModify,
					Path:      path,
					Primitive: oldNode.primitive,
					OldValue:  oldNode.config,
					NewValue:  newNode.config,
					Details:   map[string]interface{}{"field": "config"},
				})
			}
		} else {
			// Check if moved (same instance ID at different path)
			if oldNode.instanceID != "" {
				if movedTo, ok := newByID[oldNode.instanceID]; ok {
					result.Operations = append(result.Operations, DiffOp{
						Type:      OpMove,
						Path:      path,
						Primitive: oldNode.primitive,
						OldValue:  path,
						NewValue:  movedTo.path,
						Details:   map[string]interface{}{"instance_id": oldNode.instanceID},
					})
					movedIDs[oldNode.instanceID] = true
					continue
				}
			}
			result.Operations = append(result.Operations, DiffOp{
				Type:      OpRemove,
				Path:      path,
				Primitive: oldNode.primitive,
			})
		}
	}

	// Detect additions
	for path, newNode := range newNodes {
		if _, ok := oldNodes[path]; !ok {
			if newNode.instanceID != "" && movedIDs[newNode.instanceID] {
				continue
			}
			result.Operations = append(result.Operations, DiffOp{
				Type:      OpAdd,
				Path:      path,
				Primitive: newNode.primitive,
				NewValue:  newNode.config,
			})
		}
	}

	// Sort for deterministic output
	sort.Slice(result.Operations, func(i, j int) bool {
		if result.Operations[i].Type != result.Operations[j].Type {
			typeOrder := map[OpType]int{OpRemove: 0, OpMove: 1, OpModify: 2, OpAdd: 3}
			return typeOrder[result.Operations[i].Type] < typeOrder[result.Operations[j].Type]
		}
		return result.Operations[i].Path < result.Operations[j].Path
	})

	// Diff data pipes
	pipeOps := diffDataPipes(old.DataPipes, new.DataPipes)
	result.Operations = append(result.Operations, pipeOps...)

	// Compute summary
	for _, op := range result.Operations {
		switch op.Type {
		case OpAdd:
			result.Summary.Additions++
		case OpRemove:
			result.Summary.Removals++
		case OpModify:
			result.Summary.Modifications++
		case OpMove:
			result.Summary.Moves++
		}
	}
	result.Summary.TotalChanges = len(result.Operations)

	return result
}

type nodeInfo struct {
	primitive  string
	instanceID string
	config     map[string]interface{}
	path       string
}

func flattenTree(inst *compose.PrimitiveInstance, path string, nodes map[string]*nodeInfo) {
	nodes[path] = &nodeInfo{
		primitive:  inst.Primitive,
		instanceID: inst.InstanceID,
		config:     inst.Config,
		path:       path,
	}

	for i, child := range inst.Children {
		childPath := fmt.Sprintf("%s.children[%d]", path, i)
		childInst := &compose.PrimitiveInstance{
			Primitive:  child.Primitive,
			Version:    child.Version,
			Config:     child.Config,
			Children:   child.Children,
			InstanceID: child.InstanceID,
		}
		flattenTree(childInst, childPath, nodes)
	}
}

func diffDataPipes(oldPipes, newPipes []compose.DataPipe) []DiffOp {
	var ops []DiffOp

	pipeKey := func(p compose.DataPipe) string {
		return p.From.InstanceID + ":" + p.From.Port + "->" + p.To.InstanceID + ":" + p.To.Port
	}

	oldMap := make(map[string]bool)
	for _, p := range oldPipes {
		oldMap[pipeKey(p)] = true
	}
	newMap := make(map[string]bool)
	for _, p := range newPipes {
		newMap[pipeKey(p)] = true
	}

	for key := range oldMap {
		if !newMap[key] {
			ops = append(ops, DiffOp{
				Type:    OpRemove,
				Path:    "$.data_pipes",
				Details: map[string]interface{}{"pipe": key},
			})
		}
	}
	for key := range newMap {
		if !oldMap[key] {
			ops = append(ops, DiffOp{
				Type:    OpAdd,
				Path:    "$.data_pipes",
				Details: map[string]interface{}{"pipe": key},
			})
		}
	}

	return ops
}

func hashTree(tree *compose.CompositionTree) string {
	data, _ := json.Marshal(tree)
	h := sha256.Sum256(data)
	return fmt.Sprintf("%x", h[:8])
}

func equalConfig(a, b map[string]interface{}) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	aj, _ := json.Marshal(a)
	bj, _ := json.Marshal(b)
	return string(aj) == string(bj)
}

// RenderMarkdown produces a Markdown-formatted diff with tree diagrams and annotations.
func RenderMarkdown(result *DiffResult) string {
	if result.Summary.TotalChanges == 0 {
		return "### Composition Diff\n\nNo changes detected.\n"
	}

	var sb strings.Builder
	sb.WriteString("### 📐 Composition Diff\n\n")
	sb.WriteString(fmt.Sprintf("**%d change(s)**: ", result.Summary.TotalChanges))

	parts := make([]string, 0)
	if result.Summary.Additions > 0 {
		parts = append(parts, fmt.Sprintf("🟢 %d added", result.Summary.Additions))
	}
	if result.Summary.Removals > 0 {
		parts = append(parts, fmt.Sprintf("🔴 %d removed", result.Summary.Removals))
	}
	if result.Summary.Modifications > 0 {
		parts = append(parts, fmt.Sprintf("🟡 %d modified", result.Summary.Modifications))
	}
	if result.Summary.Moves > 0 {
		parts = append(parts, fmt.Sprintf("🔵 %d moved", result.Summary.Moves))
	}
	sb.WriteString(strings.Join(parts, " | "))
	sb.WriteString("\n\n")

	sb.WriteString("```diff\n")
	for _, op := range result.Operations {
		switch op.Type {
		case OpAdd:
			sb.WriteString(fmt.Sprintf("+ [%s] %s\n", op.Primitive, op.Path))
		case OpRemove:
			sb.WriteString(fmt.Sprintf("- [%s] %s\n", op.Primitive, op.Path))
		case OpModify:
			field := ""
			if op.Details != nil {
				if f, ok := op.Details["field"]; ok {
					field = fmt.Sprintf(" (%s)", f)
				}
			}
			sb.WriteString(fmt.Sprintf("~ [%s] %s%s\n", op.Primitive, op.Path, field))
		case OpMove:
			sb.WriteString(fmt.Sprintf("! [%s] %s → %s\n", op.Primitive, op.OldValue, op.NewValue))
		}
	}
	sb.WriteString("```\n")

	sb.WriteString(fmt.Sprintf("\n<sub>Old: `%s` → New: `%s`</sub>\n", result.OldHash, result.NewHash))

	return sb.String()
}

// PRComment generates a formatted PR comment body from a diff result.
func PRComment(result *DiffResult, compositionName string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## 🔍 PrimitiveLayers Composition Review: `%s`\n\n", compositionName))
	sb.WriteString(RenderMarkdown(result))
	sb.WriteString("\n---\n")
	sb.WriteString("*Generated by `pl diff --pr`*\n")
	return sb.String()
}
