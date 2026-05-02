package compose

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"go.uber.org/zap"
)

// Engine validates and processes compositions
type Engine struct {
	registry      *primitives.Registry
	maxDepth      int
	maxPrimitives int
	logger        *zap.Logger
}

// NewEngine creates a new composition engine
func NewEngine(registry *primitives.Registry) *Engine {
	return &Engine{registry: registry, maxDepth: 10, maxPrimitives: 100, logger: zap.NewNop()}
}

// SetLogger configures the structured logger for the engine
func (e *Engine) SetLogger(logger *zap.Logger) {
	if logger != nil {
		e.logger = logger
	}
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
func (e *Engine) Validate(ctx context.Context, req ValidateRequest) ValidateResponse {
	var errors []ValidationError
	var warnings []ValidationWarning
	resolvedVersions := make(map[string]string)

	// Check for cancellation before starting
	if err := ctx.Err(); err != nil {
		return ValidateResponse{
			Valid:  false,
			Errors: []ValidationError{{Code: "CANCELLED", Path: "$", Message: "Validation cancelled"}},
		}
	}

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
	totalInstances := e.countInstances(&req.Composition.Root, nil, 0)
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
	if err := ctx.Err(); err != nil {
		return ValidateResponse{
			Valid:  false,
			Errors: []ValidationError{{Code: "CANCELLED", Path: "$", Message: "Validation cancelled"}},
		}
	}
	constraintErrors := e.checkConstraints(&req.Composition)
	errors = append(errors, constraintErrors...)

	// Stage 3: Check data pipes
	if req.Options != nil && req.Options.CheckDataTypes {
		if err := ctx.Err(); err != nil {
			return ValidateResponse{
				Valid:  false,
				Errors: []ValidationError{{Code: "CANCELLED", Path: "$", Message: "Validation cancelled"}},
			}
		}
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
