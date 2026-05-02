package compose

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// resolveComposition verifies all referenced primitives exist
func (e *Engine) resolveComposition(tree *CompositionTree, resolved map[string]string) []ValidationError {
	var errors []ValidationError

	// Resolve root
	rootErrors := e.resolveInstance(&tree.Root, "$.root", resolved)
	errors = append(errors, rootErrors...)

	// Resolve children recursively
	childErrors := e.resolveChildren(tree.Root.Children, "$.root", resolved, 1)
	errors = append(errors, childErrors...)

	return errors
}

func (e *Engine) resolveInstance(inst *PrimitiveInstance, jsonPath string, resolved map[string]string) []ValidationError {
	var errors []ValidationError

	if inst.Primitive == "" {
		errors = append(errors, ValidationError{
			Code:    "MISSING_PRIMITIVE",
			Path:    jsonPath + ".primitive",
			Message: "Primitive ID is required",
		})
		return errors
	}

	// Assign instance ID if not set
	if inst.InstanceID == "" {
		inst.InstanceID = inst.Primitive + "_" + uuid.New().String()[:8]
	}

	// Resolve version
	var p *primitives.Primitive

	if inst.Version != "" {
		var err error
		p, err = e.registry.ResolveVersion(inst.Primitive, inst.Version)
		if err != nil {
			errors = append(errors, ValidationError{
				Code:       "UNKNOWN_PRIMITIVE",
				Path:       jsonPath,
				Message:    fmt.Sprintf("Cannot resolve primitive %q version %q: %s", inst.Primitive, inst.Version, err),
				Primitive:  inst.Primitive,
				Suggestion: "Check that the primitive is registered and the version constraint is valid",
			})
			return errors
		}
	} else {
		var ok bool
		p, ok = e.registry.Get(inst.Primitive)
		if !ok {
			errors = append(errors, ValidationError{
				Code:       "UNKNOWN_PRIMITIVE",
				Path:       jsonPath,
				Message:    fmt.Sprintf("Primitive %q is not registered", inst.Primitive),
				Primitive:  inst.Primitive,
				Suggestion: "Register the primitive before using it in a composition",
			})
			return errors
		}
	}

	resolved[inst.Primitive] = p.Version
	return errors
}

func (e *Engine) resolveChildren(children []ChildAssignment, parentPath string, resolved map[string]string, depth int) []ValidationError {
	var errors []ValidationError

	if depth > e.maxDepth {
		errors = append(errors, ValidationError{
			Code:    "MAX_DEPTH_EXCEEDED",
			Path:    parentPath,
			Message: fmt.Sprintf("Composition exceeds maximum depth of %d", e.maxDepth),
		})
		return errors
	}

	for i, child := range children {
		childPath := fmt.Sprintf("%s.children[%d]", parentPath, i)

		inst := &PrimitiveInstance{
			Primitive:  child.Primitive,
			Version:    child.Version,
			Config:     child.Config,
			InstanceID: child.InstanceID,
		}
		childErrors := e.resolveInstance(inst, childPath, resolved)
		errors = append(errors, childErrors...)

		// Assign back
		children[i].InstanceID = inst.InstanceID

		// Recurse into grandchildren
		if len(child.Children) > 0 {
			grandchildErrors := e.resolveChildren(child.Children, childPath, resolved, depth+1)
			errors = append(errors, grandchildErrors...)
		}
	}

	return errors
}
