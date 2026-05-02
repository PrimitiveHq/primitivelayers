package compose

import (
	"fmt"
	"log"
	"path"
	"strings"

	"github.com/google/uuid"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// Engine validates and processes compositions
type Engine struct {
	registry      *primitives.Registry
	maxDepth      int
	maxPrimitives int
}

// NewEngine creates a new composition engine
func NewEngine(registry *primitives.Registry) *Engine {
	return &Engine{registry: registry, maxDepth: 10, maxPrimitives: 100}
}

// SetMaxDepth configures the maximum composition depth
func (e *Engine) SetMaxDepth(depth int) {
	if depth > 0 {
		e.maxDepth = depth
	}
}

// SetMaxPrimitives configures the maximum total primitive instances
func (e *Engine) SetMaxPrimitives(max int) {
	if max > 0 {
		e.maxPrimitives = max
	}
}

// Validate runs the full validation pipeline on a composition
func (e *Engine) Validate(req ValidateRequest) ValidateResponse {
	var errors []ValidationError
	var warnings []ValidationWarning
	resolvedVersions := make(map[string]string)

	// Stage 1: Parse & resolve primitives
	stage1Errors := e.resolveComposition(&req.Composition, resolvedVersions)
	errors = append(errors, stage1Errors...)

	if len(errors) > 0 {
		return ValidateResponse{
			Valid:    false,
			Errors:   errors,
			Warnings: warnings,
		}
	}

	// Enforce total primitive instance limit
	totalInstances := 0
	e.countTotalInstances(&req.Composition.Root, &totalInstances, 0)
	if totalInstances > e.maxPrimitives {
		errors = append(errors, ValidationError{
			Code:    "MAX_PRIMITIVES_EXCEEDED",
			Path:    "$",
			Message: fmt.Sprintf("Composition has %d primitive instances but maximum is %d", totalInstances, e.maxPrimitives),
		})
		return ValidateResponse{
			Valid:    false,
			Errors:   errors,
			Warnings: warnings,
		}
	}

	// Stage 2: Check constraints
	constraintErrors := e.checkConstraints(&req.Composition)
	errors = append(errors, constraintErrors...)

	// Stage 3: Check data pipes
	if req.Options != nil && req.Options.CheckDataTypes {
		pipeErrors := e.checkDataPipes(&req.Composition)
		errors = append(errors, pipeErrors...)
	}

	// Generate composition ID if valid
	var compositionID string
	if len(errors) == 0 {
		compositionID = "comp_" + uuid.New().String()[:8]
	}

	return ValidateResponse{
		Valid:            len(errors) == 0,
		Errors:           errors,
		Warnings:         warnings,
		ResolvedVersions: resolvedVersions,
		CompositionID:    compositionID,
	}
}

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

func (e *Engine) countInstances(inst *PrimitiveInstance, counts map[string]int, depth int) {
	if depth > e.maxDepth {
		return
	}
	counts[inst.Primitive]++
	for _, child := range inst.Children {
		childInst := &PrimitiveInstance{
			Primitive: child.Primitive,
			Children:  child.Children,
		}
		e.countInstances(childInst, counts, depth+1)
	}
}

func (e *Engine) countTotalInstances(inst *PrimitiveInstance, total *int, depth int) {
	if depth > e.maxDepth {
		return
	}
	*total++
	for _, child := range inst.Children {
		childInst := &PrimitiveInstance{
			Primitive: child.Primitive,
			Children:  child.Children,
		}
		e.countTotalInstances(childInst, total, depth+1)
	}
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

func (e *Engine) findAncestorDepth(current *PrimitiveInstance, targetPath string, ancestorID string, currentPath string, depth int) bool {
	if depth > e.maxDepth {
		return false
	}
	if currentPath == targetPath {
		return false
	}

	for i, child := range current.Children {
		childPath := fmt.Sprintf("%s.children[%d]", currentPath, i)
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

func (e *Engine) checkConflicts(tree *CompositionTree, counts map[string]int) []ValidationError {
	var errors []ValidationError

	for primID := range counts {
		def, ok := e.registry.Get(primID)
		if !ok || def.Constraints == nil {
			continue
		}

		for _, conflict := range def.Constraints.ConflictsWith {
			if counts[conflict] > 0 {
				errors = append(errors, ValidationError{
					Code:       "CONFLICT",
					Path:       "$",
					Message:    fmt.Sprintf("Primitive %q conflicts with %q", primID, conflict),
					Primitive:  primID,
					Constraint: "conflicts_with",
					Suggestion: fmt.Sprintf("Remove either %q or %q from the composition", primID, conflict),
				})
			}
		}
	}

	return errors
}

func (e *Engine) checkDataPipes(tree *CompositionTree) []ValidationError {
	var errors []ValidationError

	// Collect all instance IDs
	instanceIDs := make(map[string]string) // instanceID -> primitiveID
	e.collectInstanceIDs(&tree.Root, instanceIDs)

	for i, pipe := range tree.DataPipes {
		pipePath := fmt.Sprintf("$.data_pipes[%d]", i)

		// Validate transform if present
		if pipe.Transform != nil {
			if !isValidTransformType(pipe.Transform.Type) {
				errors = append(errors, ValidationError{
					Code:       "INVALID_TRANSFORM_TYPE",
					Path:       pipePath + ".transform.type",
					Message:    fmt.Sprintf("Unknown transform type %q; allowed: jmespath, jsonpath, identity", pipe.Transform.Type),
					Suggestion: "Use one of: jmespath, jsonpath, identity",
				})
			}
			if len(pipe.Transform.Expression) > 1024 {
				errors = append(errors, ValidationError{
					Code:    "EXPRESSION_TOO_LONG",
					Path:    pipePath + ".transform.expression",
					Message: fmt.Sprintf("Transform expression is %d characters but maximum is 1024", len(pipe.Transform.Expression)),
				})
			}
		}

		// Check from endpoint
		fromPrimID, ok := instanceIDs[pipe.From.InstanceID]
		if !ok {
			errors = append(errors, ValidationError{
				Code:    "INVALID_PIPE",
				Path:    pipePath + ".from",
				Message: fmt.Sprintf("Instance %q not found in composition", pipe.From.InstanceID),
			})
			continue
		}

		// Check to endpoint
		toPrimID, ok := instanceIDs[pipe.To.InstanceID]
		if !ok {
			errors = append(errors, ValidationError{
				Code:    "INVALID_PIPE",
				Path:    pipePath + ".to",
				Message: fmt.Sprintf("Instance %q not found in composition", pipe.To.InstanceID),
			})
			continue
		}

		// Check ports exist
		fromDef, fromOk := e.registry.Get(fromPrimID)
		toDef, toOk := e.registry.Get(toPrimID)

		if fromOk && !hasOutputPort(fromDef, pipe.From.Port) {
			errors = append(errors, ValidationError{
				Code:    "INVALID_PORT",
				Path:    pipePath + ".from.port",
				Message: fmt.Sprintf("Primitive %q has no output port %q", fromPrimID, pipe.From.Port),
			})
		}

		if toOk && !hasInputPort(toDef, pipe.To.Port) {
			errors = append(errors, ValidationError{
				Code:    "INVALID_PORT",
				Path:    pipePath + ".to.port",
				Message: fmt.Sprintf("Primitive %q has no input port %q", toPrimID, pipe.To.Port),
			})
		}
	}

	return errors
}

func (e *Engine) collectInstanceIDs(inst *PrimitiveInstance, ids map[string]string) {
	e.collectInstanceIDsDepth(inst, ids, 0)
}

func (e *Engine) collectInstanceIDsDepth(inst *PrimitiveInstance, ids map[string]string, depth int) {
	if depth > e.maxDepth {
		return
	}
	if inst.InstanceID != "" {
		ids[inst.InstanceID] = inst.Primitive
	}
	for _, child := range inst.Children {
		childInst := &PrimitiveInstance{
			Primitive:  child.Primitive,
			InstanceID: child.InstanceID,
			Children:   child.Children,
		}
		e.collectInstanceIDsDepth(childInst, ids, depth+1)
	}
}

func hasOutputPort(p *primitives.Primitive, portName string) bool {
	for _, port := range p.Schema.OutputPorts {
		if port.Name == portName {
			return true
		}
	}
	return false
}

func hasInputPort(p *primitives.Primitive, portName string) bool {
	for _, port := range p.Schema.InputPorts {
		if port.Name == portName {
			return true
		}
	}
	return false
}

// matchesAnyPattern checks if an ID matches any glob-like pattern
func matchesAnyPattern(id string, patterns []string) bool {
	for _, pattern := range patterns {
		if pattern == "*" {
			return true
		}
		matched, err := path.Match(pattern, id)
		if err != nil {
			log.Printf("Warning: malformed constraint pattern %q: %v", pattern, err)
			continue
		}
		if matched {
			return true
		}
	}
	return false
}

var validTransformTypes = map[string]bool{
	"jmespath": true,
	"jsonpath": true,
	"identity": true,
}

func isValidTransformType(t string) bool {
	return validTransformTypes[t]
}
