package policy

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeTestTree() *compose.CompositionTree {
	return &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
				{Slot: "default", Primitive: "data-table"},
			},
		},
	}
}

func TestAllowByDefault(t *testing.T) {
	engine := NewEngine()
	decision := engine.Evaluate(makeTestTree(), EvalContext{})
	assert.True(t, decision.Allowed)
	assert.Empty(t, decision.Violations)
}

func TestDenyByPrimitiveID(t *testing.T) {
	engine := NewEngine()
	engine.AddPolicy(&Policy{
		ID:      "deny-data-table",
		Name:    "Deny data-table",
		Enabled: true,
		Rules: []Rule{
			{
				ID:          "r1",
				Description: "data-table is restricted",
				Effect:      EffectDeny,
				Conditions: []Condition{
					{Field: "primitive.id", Operator: "equals", Value: "data-table"},
				},
			},
		},
	})

	decision := engine.Evaluate(makeTestTree(), EvalContext{})
	assert.False(t, decision.Allowed)
	require.Len(t, decision.Violations, 1)
	assert.Equal(t, "data-table", decision.Violations[0].PrimitiveID)
}

func TestDenyByRole(t *testing.T) {
	engine := NewEngine()
	engine.AddPolicy(&Policy{
		ID:      "role-restrict",
		Name:    "Role-based restriction",
		Enabled: true,
		Rules: []Rule{
			{
				ID:          "r1",
				Description: "viewers cannot use data-table",
				Effect:      EffectDeny,
				Conditions: []Condition{
					{Field: "primitive.id", Operator: "equals", Value: "data-table"},
					{Field: "user.role", Operator: "equals", Value: "viewer"},
				},
			},
		},
	})

	// viewer is denied
	decision := engine.Evaluate(makeTestTree(), EvalContext{UserRole: "viewer"})
	assert.False(t, decision.Allowed)

	// admin is allowed
	decision = engine.Evaluate(makeTestTree(), EvalContext{UserRole: "admin"})
	assert.True(t, decision.Allowed)
}

func TestDenyBySecurityTier(t *testing.T) {
	engine := NewEngine()
	engine.AddPolicy(&Policy{
		ID:      "tier-restrict",
		Name:    "Security tier restriction",
		Enabled: true,
		Rules: []Rule{
			{
				ID:     "r1",
				Effect: EffectDeny,
				Conditions: []Condition{
					{Field: "primitive.id", Operator: "matches", Value: "data-*"},
					{Field: "security_tier", Operator: "equals", Value: "public"},
				},
			},
		},
	})

	decision := engine.Evaluate(makeTestTree(), EvalContext{SecurityTier: "public"})
	assert.False(t, decision.Allowed)

	decision = engine.Evaluate(makeTestTree(), EvalContext{SecurityTier: "internal"})
	assert.True(t, decision.Allowed)
}

func TestDisabledPolicySkipped(t *testing.T) {
	engine := NewEngine()
	engine.AddPolicy(&Policy{
		ID:      "disabled",
		Name:    "Disabled policy",
		Enabled: false,
		Rules: []Rule{
			{
				ID:     "r1",
				Effect: EffectDeny,
				Conditions: []Condition{
					{Field: "primitive.id", Operator: "equals", Value: "metric-card"},
				},
			},
		},
	})

	decision := engine.Evaluate(makeTestTree(), EvalContext{})
	assert.True(t, decision.Allowed)
}

func TestSimulateMode(t *testing.T) {
	engine := NewEngine()
	engine.AddPolicy(&Policy{
		ID:      "sim-test",
		Name:    "Simulation test",
		Enabled: true,
		Rules: []Rule{
			{
				ID:     "r1",
				Effect: EffectDeny,
				Conditions: []Condition{
					{Field: "primitive.id", Operator: "equals", Value: "metric-card"},
				},
			},
		},
	})

	decision := engine.Simulate(makeTestTree(), EvalContext{})
	assert.False(t, decision.Allowed)

	// Simulate should not add to audit log
	assert.Empty(t, engine.AuditLog(10))
}

func TestAuditLog(t *testing.T) {
	engine := NewEngine()
	engine.AddPolicy(&Policy{
		ID:      "audit-test",
		Name:    "Audit test",
		Enabled: true,
		Rules: []Rule{
			{ID: "r1", Effect: EffectDeny, Conditions: []Condition{
				{Field: "primitive.id", Operator: "equals", Value: "never-match"},
			}},
		},
	})

	engine.Evaluate(makeTestTree(), EvalContext{UserRole: "admin"})
	engine.Evaluate(makeTestTree(), EvalContext{UserRole: "viewer"})

	log := engine.AuditLog(10)
	assert.Len(t, log, 2)
	assert.Equal(t, "allowed", log[0].Decision)
}

func TestPolicyCRUD(t *testing.T) {
	engine := NewEngine()

	// Create
	err := engine.AddPolicy(&Policy{ID: "p1", Name: "Policy 1", Enabled: true})
	require.NoError(t, err)

	// Read
	p, ok := engine.GetPolicy("p1")
	require.True(t, ok)
	assert.Equal(t, "Policy 1", p.Name)

	// Update
	p.Name = "Updated"
	err = engine.UpdatePolicy(p)
	require.NoError(t, err)
	p2, _ := engine.GetPolicy("p1")
	assert.Equal(t, "Updated", p2.Name)

	// List
	list := engine.ListPolicies()
	assert.Len(t, list, 1)

	// Delete
	engine.RemovePolicy("p1")
	_, ok = engine.GetPolicy("p1")
	assert.False(t, ok)
}

func TestInOperator(t *testing.T) {
	engine := NewEngine()
	engine.AddPolicy(&Policy{
		ID:      "in-test",
		Name:    "In operator",
		Enabled: true,
		Rules: []Rule{
			{
				ID:     "r1",
				Effect: EffectDeny,
				Conditions: []Condition{
					{Field: "primitive.id", Operator: "in", Value: []interface{}{"metric-card", "data-table"}},
				},
			},
		},
	})

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "metric-card",
		},
	}
	decision := engine.Evaluate(tree, EvalContext{})
	assert.False(t, decision.Allowed)
}
