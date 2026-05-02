package compose

import (
	"context"
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRegistry() *primitives.Registry {
	reg := primitives.NewRegistry()

	reg.Register(&primitives.Primitive{
		ID:      "layout-grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "arrange-children-in-grid"},
		Schema: primitives.PrimitiveSchema{
			Slots: []primitives.SlotDeclaration{
				{Name: "default", AllowedKinds: []string{"ui", "layout", "composite"}},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			CanContain:  []string{"*"},
			AllowedIn:   []string{"layout-*", "data-*", "root"},
			MinChildren: 1,
			MaxChildren: 50,
		},
	})

	reg.Register(&primitives.Primitive{
		ID:      "layout-stack",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "arrange-children-stack"},
		Constraints: &primitives.CompositionConstraints{
			CanContain: []string{"*"},
			AllowedIn:  []string{"layout-*", "root"},
		},
	})

	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.2.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-single-metric"},
		Schema: primitives.PrimitiveSchema{
			InputPorts: []primitives.Port{
				{Name: "data", Description: "External data input"},
			},
			OutputPorts: []primitives.Port{
				{Name: "selected_metric", Description: "Selected metric"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn:    []string{"layout-*", "dashboard-*"},
			MaxInstances: 20,
		},
	})

	reg.Register(&primitives.Primitive{
		ID:      "timeseries-chart",
		Version: "2.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-time-series"},
		Schema: primitives.PrimitiveSchema{
			InputPorts: []primitives.Port{
				{Name: "data", Description: "Chart data"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"layout-*"},
		},
	})

	reg.Register(&primitives.Primitive{
		ID:      "data-source",
		Version: "1.0.0",
		Kind:    primitives.KindDataSource,
		Intent:  primitives.Intent{Primary: "provide-data"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{
				{Name: "data", Description: "Data output"},
			},
			Slots: []primitives.SlotDeclaration{
				{Name: "content"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			CanContain: []string{"*"},
		},
	})

	reg.Register(&primitives.Primitive{
		ID:      "legacy-chart",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-legacy"},
		Constraints: &primitives.CompositionConstraints{
			ConflictsWith: []string{"timeseries-chart"},
		},
	})

	return reg
}

func TestValidateValidComposition(t *testing.T) {
	reg := setupTestRegistry()
	engine := NewEngine(reg)

	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive: "layout-grid",
				Config:    map[string]interface{}{"columns": 2},
				Children: []ChildAssignment{
					{
						Slot:      "default",
						Primitive: "metric-card",
						Config:    map[string]interface{}{"metric": "revenue"},
					},
					{
						Slot:      "default",
						Primitive: "metric-card",
						Config:    map[string]interface{}{"metric": "users"},
					},
				},
			},
		},
	})

	assert.True(t, result.Valid)
	assert.Empty(t, result.Errors)
	assert.NotEmpty(t, result.CompositionID)
}

func TestValidateUnknownPrimitive(t *testing.T) {
	reg := setupTestRegistry()
	engine := NewEngine(reg)

	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive: "nonexistent-widget",
			},
		},
	})

	assert.False(t, result.Valid)
	require.Len(t, result.Errors, 1)
	assert.Equal(t, "UNKNOWN_PRIMITIVE", result.Errors[0].Code)
}

func TestValidateAllowedInConstraint(t *testing.T) {
	reg := setupTestRegistry()
	engine := NewEngine(reg)

	// metric-card not allowed in data-source (only layout-* and dashboard-*)
	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive: "data-source",
				Children: []ChildAssignment{
					{
						Slot:      "content",
						Primitive: "metric-card",
						Config:    map[string]interface{}{"metric": "revenue"},
					},
				},
			},
		},
	})

	assert.False(t, result.Valid)
	hasConstraintViolation := false
	for _, err := range result.Errors {
		if err.Code == "CONSTRAINT_VIOLATION" && err.Constraint == "allowed_in" {
			hasConstraintViolation = true
		}
	}
	assert.True(t, hasConstraintViolation, "Expected allowed_in constraint violation")
}

func TestValidateConflicts(t *testing.T) {
	reg := setupTestRegistry()
	engine := NewEngine(reg)

	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive: "layout-grid",
				Children: []ChildAssignment{
					{Slot: "default", Primitive: "timeseries-chart"},
					{Slot: "default", Primitive: "legacy-chart"},
				},
			},
		},
	})

	assert.False(t, result.Valid)
	hasConflict := false
	for _, err := range result.Errors {
		if err.Code == "CONFLICT" {
			hasConflict = true
		}
	}
	assert.True(t, hasConflict, "Expected conflict error")
}

func TestValidateDataPipes(t *testing.T) {
	reg := setupTestRegistry()
	engine := NewEngine(reg)

	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive:  "data-source",
				InstanceID: "ds1",
				Children: []ChildAssignment{
					{
						Slot:       "content",
						Primitive:  "layout-grid",
						InstanceID: "grid1",
						Children: []ChildAssignment{
							{
								Slot:       "default",
								Primitive:  "metric-card",
								InstanceID: "mc1",
							},
						},
					},
				},
			},
			DataPipes: []DataPipe{
				{
					From: PipeEndpoint{InstanceID: "ds1", Port: "data"},
					To:   PipeEndpoint{InstanceID: "mc1", Port: "data"},
				},
			},
		},
		Options: &ValidateOptions{CheckDataTypes: true},
	})

	assert.True(t, result.Valid, "Expected valid composition with data pipes, errors: %v", result.Errors)
}

func TestValidateInvalidDataPipe(t *testing.T) {
	reg := setupTestRegistry()
	engine := NewEngine(reg)

	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive:  "layout-grid",
				InstanceID: "grid1",
				Children: []ChildAssignment{
					{Slot: "default", Primitive: "metric-card", InstanceID: "mc1"},
				},
			},
			DataPipes: []DataPipe{
				{
					From: PipeEndpoint{InstanceID: "nonexistent", Port: "data"},
					To:   PipeEndpoint{InstanceID: "mc1", Port: "data"},
				},
			},
		},
		Options: &ValidateOptions{CheckDataTypes: true},
	})

	assert.False(t, result.Valid)
	hasInvalidPipe := false
	for _, err := range result.Errors {
		if err.Code == "INVALID_PIPE" {
			hasInvalidPipe = true
		}
	}
	assert.True(t, hasInvalidPipe)
}

func TestValidateMinChildren(t *testing.T) {
	reg := setupTestRegistry()
	engine := NewEngine(reg)

	// layout-grid requires at least 1 child
	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive: "layout-grid",
				Children:  []ChildAssignment{},
			},
		},
	})

	assert.False(t, result.Valid)
	hasMinChildError := false
	for _, err := range result.Errors {
		if err.Constraint == "min_children" {
			hasMinChildError = true
		}
	}
	assert.True(t, hasMinChildError)
}
