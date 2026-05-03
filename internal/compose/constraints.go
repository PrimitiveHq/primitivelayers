package compose

import (
	"fmt"
	"path"
	"strings"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// checkConstraints validates composition constraints
func (e *Engine) checkConstraints(tree *CompositionTree) []ValidationError {
	var errors []ValidationError

	// Count instances of each primitive
	instanceCounts := make(map[string]int)
	e.countInstances(&tree.Root, instanceCounts, 0)

	// Check root primitive constraints
	rootDef, ok := e.registry.Get(tree.Root.Primitive)
	if !ok {
		return errors // Already caught in resolution
	}

	// Check max_instances for root
	if rootDef.Constraints != nil && rootDef.Constraints.MaxInstances > 0 {
		if instanceCounts[tree.Root.Primitive] > rootDef.Constraints.MaxInstances {
			errors = append(errors, ValidationError{
				Code:       "MAX_INSTANCES_EXCEEDED",
				Path:       "$.root",
				Message:    fmt.Sprintf("Primitive %q has %d instances but max is %d", tree.Root.Primitive, instanceCounts[tree.Root.Primitive], rootDef.Constraints.MaxInstances),
				Primitive:  tree.Root.Primitive,
				Constraint: "max_instances",
			})
		}
	}

	// Check children constraints
	childErrors := e.checkChildConstraints(tree.Root.Children, &tree.Root, "$.root", instanceCounts, tree, 1)
	errors = append(errors, childErrors...)

	// Check conflicts globally
	conflictErrors := e.checkConflicts(tree, instanceCounts)
	errors = append(errors, conflictErrors...)

	return errors
}

func (e *Engine) checkChildConstraints(children []ChildAssignment, parent *PrimitiveInstance, parentPath string, counts map[string]int, tree *CompositionTree, depth int) []ValidationError {
	var errors []ValidationError

	if depth > e.maxDepth {
		return errors // already caught in resolveChildren
	}

	parentDef, parentOk := e.registry.Get(parent.Primitive)

	for i, child := range children {
		childPath := fmt.Sprintf("%s.children[%d]", parentPath, i)

		childDef, ok := e.registry.Get(child.Primitive)
		if !ok {
			continue
		}

		// Check allowed_in constraint
		if childDef.Constraints != nil && len(childDef.Constraints.AllowedIn) > 0 {
			if !matchesAnyPattern(parent.Primitive, childDef.Constraints.AllowedIn) {
				errors = append(errors, ValidationError{
					Code:       "CONSTRAINT_VIOLATION",
					Path:       childPath,
					Message:    fmt.Sprintf("Primitive %q is not allowed inside %q", child.Primitive, parent.Primitive),
					Primitive:  child.Primitive,
					Constraint: "allowed_in",
					Suggestion: fmt.Sprintf("Place %q inside one of: %s", child.Primitive, strings.Join(childDef.Constraints.AllowedIn, ", ")),
				})
			}
		}

		// Check can_contain constraint on parent
		if parentOk && parentDef.Constraints != nil && len(parentDef.Constraints.CanContain) > 0 {
			if !matchesAnyPattern(child.Primitive, parentDef.Constraints.CanContain) {
				errors = append(errors, ValidationError{
					Code:       "CONSTRAINT_VIOLATION",
					Path:       childPath,
					Message:    fmt.Sprintf("Primitive %q cannot contain %q", parent.Primitive, child.Primitive),
					Primitive:  parent.Primitive,
					Constraint: "can_contain",
				})
			}
		}

		// Check max_instances
		if childDef.Constraints != nil && childDef.Constraints.MaxInstances > 0 {
			if counts[child.Primitive] > childDef.Constraints.MaxInstances {
				errors = append(errors, ValidationError{
					Code:       "MAX_INSTANCES_EXCEEDED",
					Path:       childPath,
					Message:    fmt.Sprintf("Primitive %q has %d instances but max is %d", child.Primitive, counts[child.Primitive], childDef.Constraints.MaxInstances),
					Primitive:  child.Primitive,
					Constraint: "max_instances",
				})
			}
		}

		// Check requires constraints
		if childDef.Constraints != nil {
			for _, req := range childDef.Constraints.Requires {
				switch req.Relationship {
				case primitives.RelAncestor:
					if !e.hasAncestor(tree, childPath, req.PrimitiveID) {
						errors = append(errors, ValidationError{
							Code:       "CONSTRAINT_VIOLATION",
							Path:       childPath,
							Message:    fmt.Sprintf("Primitive %q requires %q as an ancestor", child.Primitive, req.PrimitiveID),
							Primitive:  child.Primitive,
							Constraint: "requires",
							Suggestion: fmt.Sprintf("Wrap the composition in a %q primitive", req.PrimitiveID),
						})
					}
				case primitives.RelAnywhere:
					if counts[req.PrimitiveID] == 0 {
						errors = append(errors, ValidationError{
							Code:       "CONSTRAINT_VIOLATION",
							Path:       childPath,
							Message:    fmt.Sprintf("Primitive %q requires %q to be present in the composition", child.Primitive, req.PrimitiveID),
							Primitive:  child.Primitive,
							Constraint: "requires",
						})
					}
				}
			}
		}

		// Recurse into grandchildren
		childInst := &PrimitiveInstance{
			Primitive:  child.Primitive,
			Version:    child.Version,
			Config:     child.Config,
			InstanceID: child.InstanceID,
		}
		if len(child.Children) > 0 {
			grandchildErrors := e.checkChildConstraints(child.Children, childInst, childPath, counts, tree, depth+1)
			errors = append(errors, grandchildErrors...)
		}
	}

	// Check min/max children on parent
	if parentOk && parentDef.Constraints != nil {
		childCount := len(children)
		if parentDef.Constraints.MinChildren > 0 && childCount < parentDef.Constraints.MinChildren {
			errors = append(errors, ValidationError{
				Code:       "CONSTRAINT_VIOLATION",
				Path:       parentPath,
				Message:    fmt.Sprintf("Primitive %q requires at least %d children but has %d", parent.Primitive, parentDef.Constraints.MinChildren, childCount),
				Primitive:  parent.Primitive,
				Constraint: "min_children",
			})
		}
		if parentDef.Constraints.MaxChildren > 0 && childCount > parentDef.Constraints.MaxChildren {
			errors = append(errors, ValidationError{
				Code:       "CONSTRAINT_VIOLATION",
				Path:       parentPath,
				Message:    fmt.Sprintf("Primitive %q allows at most %d children but has %d", parent.Primitive, parentDef.Constraints.MaxChildren, childCount),
				Primitive:  parent.Primitive,
				Constraint: "max_children",
			})
		}
	}

	return errors
}

// countInstances recursively counts instances of each primitive by ID,
// and returns the total number of instances.
func (e *Engine) countInstances(inst *PrimitiveInstance, counts map[string]int, depth int) int {
	if depth > e.maxDepth {
		return 0
	}
	total := 1
	if counts != nil {
		counts[inst.Primitive]++
	}
	for _, child := range inst.Children {
		childInst := &PrimitiveInstance{
			Primitive: child.Primitive,
			Children:  child.Children,
		}
		total += e.countInstances(childInst, counts, depth+1)
	}
	return total
}

func (e *Engine) hasAncestor(tree *CompositionTree, childPath string, ancestorID string) bool {
	if tree.Root.Primitive == ancestorID {
		return true
	}
	return e.findAncestor(&tree.Root, childPath, ancestorID, "$.root")
}

func (e *Engine) findAncestor(current *PrimitiveInstance, targetPath string, ancestorID string, currentPath string) bool {
	return e.findAncestorDepth(current, targetPath, ancestorID, currentPath, 0)
}

// findAncestorDepth walks the composition tree to determine whether ancestorID
// appears on the path from the root to targetPath. It uses JSONPath string
// prefix matching: if targetPath starts with a child's path, that child is on
// the ancestor chain. The algorithm recurses only into the matching branch,
// keeping the search O(depth) rather than O(nodes).
func (e *Engine) findAncestorDepth(current *PrimitiveInstance, targetPath string, ancestorID string, currentPath string, depth int) bool {
	if depth > e.maxDepth {
		return false
	}
	if currentPath == targetPath {
		return false
	}

	for i, child := range current.Children {
		childPath := fmt.Sprintf("%s.children[%d]", currentPath, i)
		// If targetPath starts with childPath, the target is a descendant of
		// this child — so current and child are both ancestors of the target.
		if strings.HasPrefix(targetPath, childPath) {
			if current.Primitive == ancestorID {
				return true
			}
			if child.Primitive == ancestorID && childPath != targetPath {
				return true
			}
			childInst := &PrimitiveInstance{
				Primitive: child.Primitive,
				Children:  child.Children,
			}
			return e.findAncestorDepth(childInst, targetPath, ancestorID, childPath, depth+1)
		}
	}

	return false
}

// matchesAnyPattern checks if an ID matches any glob-like pattern.
// Malformed patterns are silently treated as non-matching; callers should
// validate patterns at registration time rather than at every composition check.
func matchesAnyPattern(id string, patterns []string) bool {
	for _, pattern := range patterns {
		if pattern == "*" {
			return true
		}
		matched, err := path.Match(pattern, id)
		if err != nil {
			// Malformed patterns are treated as non-matching; callers should
			// validate patterns before registration.
			continue
		}
		if matched {
			return true
		}
	}
	return false
}
