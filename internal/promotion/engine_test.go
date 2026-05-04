package promotion

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Ensure fmt is used
var _ = fmt.Sprintf

func setupEngine() *Engine {
	e := NewEngine()
	e.Configure(&EnvironmentConfig{
		Environments: []Environment{
			{Name: EnvDev, Description: "Development"},
			{Name: EnvStaging, Description: "Staging", RequiresApproval: false,
				PromotionRules: []PromotionRule{
					{ID: "tests", Description: "Tests must pass", Type: "tests_pass", Required: true},
				},
			},
			{Name: EnvProd, Description: "Production", RequiresApproval: true,
				AllowedApprovers: []string{"lead-1", "lead-2"},
				PromotionRules: []PromotionRule{
					{ID: "policies", Description: "All policies must pass", Type: "policy_pass", Required: true},
					{ID: "no-deprecated", Description: "No deprecated primitives", Type: "no_deprecated", Required: true},
				},
			},
		},
		PromotionOrder: []EnvironmentName{EnvDev, EnvStaging, EnvProd},
	})
	return e
}

func TestNewEngine(t *testing.T) {
	e := NewEngine()
	assert.NotNil(t, e)
	assert.Len(t, e.ListEnvironments(), 0)
}

func TestConfigure(t *testing.T) {
	e := setupEngine()
	assert.Len(t, e.ListEnvironments(), 3)

	env, ok := e.GetEnvironment(EnvProd)
	assert.True(t, ok)
	assert.True(t, env.RequiresApproval)
}

func TestPromote_DevToStaging(t *testing.T) {
	e := setupEngine()

	result := e.Promote(PromotionRequest{
		CompositionID: "comp-1",
		TargetEnv:     EnvStaging,
	})

	assert.True(t, result.Success)
	assert.Equal(t, EnvDev, result.FromEnv)
	assert.Equal(t, EnvStaging, result.ToEnv)
	assert.Equal(t, EnvStaging, e.GetCompositionEnv("comp-1"))
}

func TestPromote_StagingToProd_RequiresApproval(t *testing.T) {
	e := setupEngine()
	e.SetCompositionEnv("comp-1", EnvStaging)

	// Without approval
	result := e.Promote(PromotionRequest{
		CompositionID: "comp-1",
		TargetEnv:     EnvProd,
	})
	assert.False(t, result.Success)
	assert.Contains(t, result.Error, "requires approval")

	// With approval from unauthorized user
	result = e.Promote(PromotionRequest{
		CompositionID: "comp-1",
		TargetEnv:     EnvProd,
		Approved:      true,
		Approver:      "random-user",
	})
	assert.False(t, result.Success)
	assert.Contains(t, result.Error, "not in the allowed approvers")

	// With proper approval
	result = e.Promote(PromotionRequest{
		CompositionID: "comp-1",
		TargetEnv:     EnvProd,
		Approved:      true,
		Approver:      "lead-1",
	})
	assert.True(t, result.Success)
	assert.Equal(t, EnvProd, e.GetCompositionEnv("comp-1"))
}

func TestPromote_InvalidOrder(t *testing.T) {
	e := setupEngine()

	// Try to skip staging
	result := e.Promote(PromotionRequest{
		CompositionID: "comp-1",
		TargetEnv:     EnvProd,
	})
	assert.False(t, result.Success)
	assert.Contains(t, result.Error, "cannot promote")
}

func TestPromote_UnknownEnvironment(t *testing.T) {
	e := setupEngine()

	result := e.Promote(PromotionRequest{
		CompositionID: "comp-1",
		TargetEnv:     "unknown",
	})
	assert.False(t, result.Success)
	assert.Contains(t, result.Error, "unknown environment")
}

func TestRollback(t *testing.T) {
	e := setupEngine()
	e.SetCompositionEnv("comp-1", EnvStaging)

	result := e.Rollback("comp-1")
	assert.True(t, result.Success)
	assert.Equal(t, EnvDev, result.ToEnv)
	assert.Equal(t, EnvDev, e.GetCompositionEnv("comp-1"))
}

func TestRollback_AlreadyInDev(t *testing.T) {
	e := setupEngine()

	result := e.Rollback("comp-1")
	assert.False(t, result.Success)
	assert.Contains(t, result.Error, "already in dev")
}

func TestHistory(t *testing.T) {
	e := setupEngine()

	e.Promote(PromotionRequest{CompositionID: "comp-1", TargetEnv: EnvStaging})
	e.Promote(PromotionRequest{CompositionID: "comp-2", TargetEnv: EnvStaging})

	all := e.History("", 0)
	assert.Len(t, all, 2)

	filtered := e.History("comp-1", 0)
	assert.Len(t, filtered, 1)
}

func TestHistory_Limit(t *testing.T) {
	e := setupEngine()

	for i := 0; i < 5; i++ {
		e.Promote(PromotionRequest{
			CompositionID: fmt.Sprintf("comp-%d", i),
			TargetEnv:     EnvStaging,
		})
	}

	limited := e.History("", 3)
	assert.Len(t, limited, 3)
}

func TestCustomValidator(t *testing.T) {
	e := setupEngine()

	e.AddValidator(func(compID string, env EnvironmentName) *PromotionCheck {
		if compID == "blocked-comp" {
			return &PromotionCheck{
				RuleID:   "custom-check",
				Passed:   false,
				Required: true,
				Message:  "Blocked by custom validator",
			}
		}
		return nil
	})

	result := e.Promote(PromotionRequest{
		CompositionID: "blocked-comp",
		TargetEnv:     EnvStaging,
	})
	assert.False(t, result.Success)

	result = e.Promote(PromotionRequest{
		CompositionID: "allowed-comp",
		TargetEnv:     EnvStaging,
	})
	assert.True(t, result.Success)
}

func TestAddEnvironment(t *testing.T) {
	e := NewEngine()
	err := e.AddEnvironment(&Environment{Name: "qa", Description: "QA"})
	require.NoError(t, err)

	_, ok := e.GetEnvironment("qa")
	assert.True(t, ok)
}

func TestAddEnvironment_NoName(t *testing.T) {
	e := NewEngine()
	err := e.AddEnvironment(&Environment{})
	assert.Error(t, err)
}
