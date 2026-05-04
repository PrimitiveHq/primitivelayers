package abac

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEngine(t *testing.T) {
	e := NewEngine()
	assert.NotNil(t, e)
	assert.Empty(t, e.ListPolicies())
}

func TestAddAndGetPolicy(t *testing.T) {
	e := NewEngine()
	err := e.AddPolicy(&ABACPolicy{
		ID:      "test-policy",
		Name:    "Test",
		Enabled: true,
		Rules: []ABACRule{
			{
				ID:     "allow-admin",
				Effect: EffectAllow,
				Subjects: SubjectMatcher{
					Roles: []string{"admin"},
				},
				Actions: []Action{ActionCompose, ActionValidate},
			},
		},
	})
	require.NoError(t, err)

	p, ok := e.GetPolicy("test-policy")
	assert.True(t, ok)
	assert.Equal(t, "Test", p.Name)
}

func TestEvaluate_DefaultDeny(t *testing.T) {
	e := NewEngine()
	decision := e.Evaluate(AccessRequest{
		Subject: SubjectAttributes{Role: "viewer"},
		Action:  ActionCompose,
		Resource: ResourcePattern{Type: "composition", IDPattern: "test-comp"},
	})
	assert.False(t, decision.Allowed)
	assert.Contains(t, decision.Reason, "default deny")
}

func TestEvaluate_AllowByRole(t *testing.T) {
	e := NewEngine()
	e.AddPolicy(&ABACPolicy{
		ID:      "admin-policy",
		Enabled: true,
		Rules: []ABACRule{
			{
				ID:          "allow-admin",
				Description: "Admins can compose",
				Effect:      EffectAllow,
				Subjects:    SubjectMatcher{Roles: []string{"admin"}},
				Actions:     []Action{ActionCompose},
			},
		},
	})

	decision := e.Evaluate(AccessRequest{
		Subject: SubjectAttributes{Role: "admin"},
		Action:  ActionCompose,
	})
	assert.True(t, decision.Allowed)
	assert.Equal(t, "allow-admin", decision.MatchedRule)
}

func TestEvaluate_DenyOverridesAllow(t *testing.T) {
	e := NewEngine()
	e.AddPolicy(&ABACPolicy{
		ID:      "mixed-policy",
		Enabled: true,
		Rules: []ABACRule{
			{
				ID:     "deny-prod",
				Effect: EffectDeny,
				Subjects: SubjectMatcher{
					Envs: []string{"production"},
				},
				Actions:     []Action{ActionCompose},
				Description: "No composing in production",
			},
			{
				ID:     "allow-all",
				Effect: EffectAllow,
				Subjects: SubjectMatcher{
					Roles: []string{"developer"},
				},
				Actions: []Action{ActionCompose},
			},
		},
	})

	decision := e.Evaluate(AccessRequest{
		Subject: SubjectAttributes{Role: "developer", Env: "production"},
		Action:  ActionCompose,
	})
	assert.False(t, decision.Allowed)
}

func TestEvaluate_ResourcePattern(t *testing.T) {
	e := NewEngine()
	e.AddPolicy(&ABACPolicy{
		ID:      "resource-policy",
		Enabled: true,
		Rules: []ABACRule{
			{
				ID:     "allow-ui",
				Effect: EffectAllow,
				Subjects: SubjectMatcher{
					Roles: []string{"designer"},
				},
				Actions: []Action{ActionCompose},
				Resources: []ResourcePattern{
					{Type: "primitive", IDPattern: "ui-*"},
				},
			},
		},
	})

	allowed := e.Evaluate(AccessRequest{
		Subject:  SubjectAttributes{Role: "designer"},
		Action:   ActionCompose,
		Resource: ResourcePattern{Type: "primitive", IDPattern: "ui-card"},
	})
	assert.True(t, allowed.Allowed)

	denied := e.Evaluate(AccessRequest{
		Subject:  SubjectAttributes{Role: "designer"},
		Action:   ActionCompose,
		Resource: ResourcePattern{Type: "primitive", IDPattern: "data-source"},
	})
	assert.False(t, denied.Allowed)
}

func TestEvaluateComposition(t *testing.T) {
	e := NewEngine()
	e.AddPolicy(&ABACPolicy{
		ID:      "comp-policy",
		Enabled: true,
		Rules: []ABACRule{
			{
				ID:       "allow-compose",
				Effect:   EffectAllow,
				Subjects: SubjectMatcher{Roles: []string{"developer"}},
				Actions:  []Action{ActionCompose},
			},
		},
	})

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "grid",
			Children: []compose.ChildAssignment{
				{Slot: "content", Primitive: "card"},
			},
		},
	}

	decisions := e.EvaluateComposition(tree, SubjectAttributes{Role: "developer"}, ActionCompose)
	assert.Len(t, decisions, 2) // grid + card
	for _, d := range decisions {
		assert.True(t, d.Allowed)
	}
}

func TestSimulate_NoAudit(t *testing.T) {
	e := NewEngine()
	e.AddPolicy(&ABACPolicy{
		ID:      "test",
		Enabled: true,
		Rules: []ABACRule{
			{
				ID:       "allow-all",
				Effect:   EffectAllow,
				Subjects: SubjectMatcher{},
				Actions:  []Action{ActionValidate},
			},
		},
	})

	e.Simulate(AccessRequest{Action: ActionValidate})
	assert.Empty(t, e.AuditLog(10))
}

func TestAuditLog(t *testing.T) {
	e := NewEngine()
	e.Evaluate(AccessRequest{
		Subject: SubjectAttributes{UserID: "user-1"},
		Action:  ActionCompose,
	})

	log := e.AuditLog(10)
	assert.Len(t, log, 1)
	assert.Equal(t, "denied", log[0].Decision)
}

func TestExtractJWTClaims(t *testing.T) {
	claims := map[string]interface{}{
		"sub":    "user-123",
		"role":   "admin",
		"team":   "platform",
		"env":    "staging",
		"groups": []interface{}{"devs", "leads"},
	}

	attrs := ExtractJWTClaims(claims)
	assert.Equal(t, "user-123", attrs.UserID)
	assert.Equal(t, "admin", attrs.Role)
	assert.Equal(t, "platform", attrs.Team)
	assert.Equal(t, "staging", attrs.Env)
	assert.Contains(t, attrs.Groups, "devs")
}

func TestLoadPolicy(t *testing.T) {
	data := []byte(`{
		"id": "test",
		"name": "Test Policy",
		"enabled": true,
		"rules": [{"id": "r1", "effect": "allow", "actions": ["compose"]}]
	}`)

	p, err := LoadPolicy(data)
	require.NoError(t, err)
	assert.Equal(t, "test", p.ID)
	assert.Len(t, p.Rules, 1)
}

func TestLoadPolicy_Invalid(t *testing.T) {
	_, err := LoadPolicy([]byte(`{}`))
	assert.Error(t, err)
}

// --- matchCondition tests ---

func TestMatchCondition_Equals(t *testing.T) {
	req := AccessRequest{
		Subject: SubjectAttributes{Role: "admin"},
		Action:  ActionCompose,
	}
	assert.True(t, matchCondition(ABACCondition{Field: "subject.role", Operator: "equals", Value: "admin"}, req))
	assert.False(t, matchCondition(ABACCondition{Field: "subject.role", Operator: "equals", Value: "viewer"}, req))
}

func TestMatchCondition_NotEquals(t *testing.T) {
	req := AccessRequest{
		Subject: SubjectAttributes{Role: "admin"},
	}
	assert.True(t, matchCondition(ABACCondition{Field: "subject.role", Operator: "not_equals", Value: "viewer"}, req))
	assert.False(t, matchCondition(ABACCondition{Field: "subject.role", Operator: "not_equals", Value: "admin"}, req))
}

func TestMatchCondition_Matches(t *testing.T) {
	req := AccessRequest{
		Resource: ResourcePattern{IDPattern: "ui-card"},
	}
	assert.True(t, matchCondition(ABACCondition{Field: "resource.id", Operator: "matches", Value: "ui-*"}, req))
	assert.False(t, matchCondition(ABACCondition{Field: "resource.id", Operator: "matches", Value: "data-*"}, req))
}

func TestMatchCondition_In(t *testing.T) {
	req := AccessRequest{
		Subject: SubjectAttributes{Env: "staging"},
	}
	assert.True(t, matchCondition(ABACCondition{
		Field: "subject.env", Operator: "in",
		Value: []interface{}{"dev", "staging", "prod"},
	}, req))
	assert.False(t, matchCondition(ABACCondition{
		Field: "subject.env", Operator: "in",
		Value: []interface{}{"dev", "prod"},
	}, req))
}

func TestMatchCondition_UnknownOperator(t *testing.T) {
	req := AccessRequest{}
	// Unknown operators return true (pass-through)
	assert.True(t, matchCondition(ABACCondition{Field: "subject.role", Operator: "unknown_op", Value: "x"}, req))
}

// --- resolveABACField tests ---

func TestResolveABACField(t *testing.T) {
	req := AccessRequest{
		Subject: SubjectAttributes{
			UserID: "user-1",
			Role:   "admin",
			Team:   "platform",
			Env:    "prod",
			Claims: map[string]string{"custom_key": "custom_val"},
		},
		Action:   ActionCompose,
		Resource: ResourcePattern{Type: "primitive", IDPattern: "ui-btn"},
	}

	tests := []struct {
		field    string
		expected interface{}
	}{
		{"subject.role", "admin"},
		{"subject.team", "platform"},
		{"subject.env", "prod"},
		{"subject.user_id", "user-1"},
		{"resource.type", "primitive"},
		{"resource.id", "ui-btn"},
		{"action", "compose"},
		{"custom_key", "custom_val"},
		{"unknown_field", ""},
	}

	for _, tc := range tests {
		t.Run(tc.field, func(t *testing.T) {
			assert.Equal(t, tc.expected, resolveABACField(tc.field, req))
		})
	}
}

func TestResolveABACField_NilClaims(t *testing.T) {
	req := AccessRequest{
		Subject: SubjectAttributes{},
	}
	assert.Equal(t, "", resolveABACField("unknown_field", req))
}

// --- hasOverlap tests ---

func TestHasOverlap(t *testing.T) {
	assert.True(t, hasOverlap([]string{"a", "b"}, []string{"b", "c"}))
	assert.False(t, hasOverlap([]string{"a", "b"}, []string{"c", "d"}))
	assert.False(t, hasOverlap([]string{}, []string{"a"}))
	assert.False(t, hasOverlap([]string{"a"}, []string{}))
	assert.False(t, hasOverlap([]string{}, []string{}))
}

// --- RemovePolicy tests ---

func TestRemovePolicy_Existing(t *testing.T) {
	e := NewEngine()
	e.AddPolicy(&ABACPolicy{ID: "p1", Name: "Test", Enabled: true})
	_, ok := e.GetPolicy("p1")
	assert.True(t, ok)

	e.RemovePolicy("p1")
	_, ok = e.GetPolicy("p1")
	assert.False(t, ok)
}

func TestRemovePolicy_NonExistent(t *testing.T) {
	e := NewEngine()
	// Should not panic
	e.RemovePolicy("nonexistent")
	assert.Empty(t, e.ListPolicies())
}

func TestAddPolicy_EmptyID(t *testing.T) {
	e := NewEngine()
	err := e.AddPolicy(&ABACPolicy{ID: "", Name: "No ID"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "required")
}
