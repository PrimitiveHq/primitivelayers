// Package compose implements the composition engine that validates composition
// trees against registered primitives, enforces constraints, and checks data
// pipe connectivity.
package compose

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/primitivelayers/primitivelayers/internal/tracing"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"go.uber.org/zap"
)

// Engine validates and processes compositions
type Engine struct {
	registry      *primitives.Registry
	maxDepth      int
	maxPrimitives int
	logger        *zap.Logger
	tracer        tracing.Tracer
}

// NewEngine creates a new composition engine.
// maxDepth defaults to 10 to prevent runaway recursion from deeply nested or
// circular compositions while supporting typical UI hierarchies.
// maxPrimitives defaults to 100 to bound CPU cost of constraint checking.
func NewEngine(registry *primitives.Registry) *Engine {
	return &Engine{registry: registry, maxDepth: 10, maxPrimitives: 100, logger: zap.NewNop(), tracer: tracing.NewNoopTracer()}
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

// SetTracer configures the tracer for composition validation.
func (e *Engine) SetTracer(t tracing.Tracer) {
	if t != nil {
		e.tracer = t
	}
}

// Validate runs the full validation pipeline on a composition
func (e *Engine) Validate(ctx context.Context, req ValidateRequest) ValidateResponse {
	ctx, rootSpan := e.tracer.Start(ctx, tracing.SpanValidate,
		tracing.Attr("composition.root_primitive", req.Composition.Root.Primitive),
	)
	defer rootSpan.End()

	var errors []ValidationError
	var warnings []ValidationWarning
	resolvedVersions := make(map[string]string)

	// Check for cancellation before starting
	if err := ctx.Err(); err != nil {
		return ValidateResponse{
			Valid:  false,
			Errors: []ValidationError{{Code: ErrCancelled, Path: "$", Message: "Validation cancelled"}},
		}
	}

	// Stage 1: Parse & resolve primitives
	_, resolveSpan := e.tracer.Start(ctx, tracing.SpanResolve)
	stage1Errors := e.resolveComposition(&req.Composition, resolvedVersions)
	errors = append(errors, stage1Errors...)
	resolveSpan.SetAttribute("resolved_count", len(resolvedVersions))
	resolveSpan.End()

	if len(errors) > 0 {
		rootSpan.SetStatus(tracing.StatusError, "resolution failed")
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
			Code:    ErrMaxPrimitivesExceeded,
			Path:    "$",
			Message: fmt.Sprintf("Composition has %d primitive instances but maximum is %d", totalInstances, e.maxPrimitives),
		})
		rootSpan.SetStatus(tracing.StatusError, "max primitives exceeded")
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
			Errors: []ValidationError{{Code: ErrCancelled, Path: "$", Message: "Validation cancelled"}},
		}
	}
	_, constraintSpan := e.tracer.Start(ctx, tracing.SpanConstraints)
	constraintErrors := e.checkConstraints(&req.Composition)
	errors = append(errors, constraintErrors...)
	constraintSpan.SetAttribute("constraint_errors", len(constraintErrors))
	constraintSpan.End()

	// Stage 2b: Check deprecations
	_, deprecationSpan := e.tracer.Start(ctx, tracing.SpanDeprecation)
	deprecationErrors, deprecationWarnings := e.checkDeprecations(&req.Composition)
	errors = append(errors, deprecationErrors...)
	warnings = append(warnings, deprecationWarnings...)
	deprecationSpan.End()

	// Stage 3: Check data pipes
	if req.Options != nil && req.Options.CheckDataTypes {
		if err := ctx.Err(); err != nil {
			return ValidateResponse{
				Valid:  false,
				Errors: []ValidationError{{Code: ErrCancelled, Path: "$", Message: "Validation cancelled"}},
			}
		}
		_, pipeSpan := e.tracer.Start(ctx, tracing.SpanPipes)
		pipeErrors := e.checkDataPipes(&req.Composition)
		errors = append(errors, pipeErrors...)
		pipeSpan.SetAttribute("pipe_errors", len(pipeErrors))
		pipeSpan.End()
	}

	// Generate a short composition ID using the first 8 hex chars of a UUID.
	// This provides ~4 billion unique IDs which is sufficient for composition
	// identification while keeping IDs human-readable in logs and URLs.
	var compositionID string
	if len(errors) == 0 {
		compositionID = "comp_" + uuid.New().String()[:8]
		rootSpan.SetStatus(tracing.StatusOK, "valid")
	} else {
		rootSpan.SetStatus(tracing.StatusError, fmt.Sprintf("%d errors", len(errors)))
	}

	rootSpan.SetAttribute("composition.valid", len(errors) == 0)
	rootSpan.SetAttribute("composition.error_count", len(errors))
	rootSpan.SetAttribute("composition.warning_count", len(warnings))

	return ValidateResponse{
		Valid:            len(errors) == 0,
		Errors:           errors,
		Warnings:         warnings,
		ResolvedVersions: resolvedVersions,
		CompositionID:    compositionID,
	}
}
