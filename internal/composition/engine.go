// Deprecated: use internal/compose for the active composition engine used by
// internal/server and cmd/pl. This package is retained for internal/api and
// internal/discovery which still depend on the model-based composition types.
package composition

import (
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/model"
	"github.com/primitivelayers/primitivelayers/internal/schema"
)

// PrimitiveResolver looks up primitive definitions by ID and optional version.
type PrimitiveResolver interface {
	GetPrimitive(id string) (*model.Primitive, bool)
	GetPrimitiveVersion(id, version string) (*model.Primitive, bool)
}

// Deprecated: use compose.Engine from internal/compose instead.
// Engine validates and processes compositions.
type Engine struct {
	resolver  PrimitiveResolver
	validator *schema.Validator
}

// NewEngine creates a new composition engine.
func NewEngine(resolver PrimitiveResolver, sv *schema.Validator) *Engine {
	return &Engine{resolver: resolver, validator: sv}
}

// Validate checks a composition against all primitive schemas and constraints.
func (e *Engine) Validate(comp *model.Composition) *model.ValidationResult {
	result := &model.ValidationResult{Valid: true}

	if comp.Name == "" {
		result.Valid = false
		result.Errors = append(result.Errors, model.ValidationError{
			Code:    "MISSING_NAME",
			Path:    "$.name",
			Message: "Composition name is required",
		})
	}

	if len(comp.Children) == 0 {
		result.Warnings = append(result.Warnings, model.ValidationWarning{
			Code:    "EMPTY_COMPOSITION",
			Path:    "$.children",
			Message: "Composition has no children",
		})
		return result
	}

	// Collect all instance counts for limit checks
	instanceCounts := make(map[string]int)
	e.countInstances(comp.Children, instanceCounts)

	for i, child := range comp.Children {
		path := fmt.Sprintf("$.children[%d]", i)
		e.validateChild(child, path, instanceCounts, result)
	}

	return result
}

const maxRecursionDepth = 50

func (e *Engine) countInstances(children []model.CompositionChild, counts map[string]int) {
	e.countInstancesDepth(children, counts, 0)
}

func (e *Engine) countInstancesDepth(children []model.CompositionChild, counts map[string]int, depth int) {
	if depth > maxRecursionDepth {
		return
	}
	for _, child := range children {
		counts[child.PrimitiveID]++
		if len(child.Children) > 0 {
			e.countInstancesDepth(child.Children, counts, depth+1)
		}
	}
}

func (e *Engine) validateChild(child model.CompositionChild, path string, instanceCounts map[string]int, result *model.ValidationResult) {
	e.validateChildDepth(child, path, instanceCounts, result, 0)
}

func (e *Engine) validateChildDepth(child model.CompositionChild, path string, instanceCounts map[string]int, result *model.ValidationResult, depth int) {
	if depth > maxRecursionDepth {
		result.Valid = false
		result.Errors = append(result.Errors, model.ValidationError{
			Code:    "MAX_DEPTH_EXCEEDED",
			Path:    path,
			Message: fmt.Sprintf("Composition exceeds maximum depth of %d", maxRecursionDepth),
		})
		return
	}

	// Existence check
	prim := e.resolvePrimitive(child, path, result)
	if prim == nil {
		return
	}

	// Schema validation
	if child.Config != nil {
		errs, err := e.validator.ValidateConfig(prim, child.Config)
		if err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, model.ValidationError{
				Code:        "SCHEMA_ERROR",
				Path:        path + ".config",
				Message:     fmt.Sprintf("Schema validation error: %v", err),
				PrimitiveID: child.PrimitiveID,
			})
		}
		for _, ve := range errs {
			result.Valid = false
			ve.PrimitiveID = child.PrimitiveID
			ve.Path = path + ".config." + ve.Path
			result.Errors = append(result.Errors, ve)
		}
	}

	// Constraint checks
	checkInstanceLimit(prim, instanceCounts, path, result)
	checkConflicts(prim, instanceCounts, path, result)
	checkLayoutConstraints(prim, child, path, result)

	// Recurse
	for i, sub := range child.Children {
		subPath := fmt.Sprintf("%s.children[%d]", path, i)
		e.validateChildDepth(sub, subPath, instanceCounts, result, depth+1)
	}
}

func (e *Engine) resolvePrimitive(child model.CompositionChild, path string, result *model.ValidationResult) *model.Primitive {
	var prim *model.Primitive
	var ok bool

	if child.Version != "" {
		prim, ok = e.resolver.GetPrimitiveVersion(child.PrimitiveID, child.Version)
	} else {
		prim, ok = e.resolver.GetPrimitive(child.PrimitiveID)
	}

	if !ok {
		result.Valid = false
		result.Errors = append(result.Errors, model.ValidationError{
			Code:        "PRIMITIVE_NOT_FOUND",
			Path:        path + ".primitive_id",
			Message:     fmt.Sprintf("Primitive %q not found", child.PrimitiveID),
			PrimitiveID: child.PrimitiveID,
		})
		return nil
	}
	return prim
}
