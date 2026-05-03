package compose

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

func FuzzValidateComposition(f *testing.F) {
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
			MaxChildren: 50,
		},
	})
	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-single-metric"},
	})

	engine := NewEngine(reg)

	// Seed corpus
	seeds := []string{
		`{"composition":{"root":{"primitive":"layout-grid","children":[{"slot":"default","primitive":"metric-card"}]}}}`,
		`{"composition":{"root":{"primitive":"unknown"}}}`,
		`{"composition":{"root":{"primitive":"layout-grid","children":[]}}}`,
		`{}`,
		`{"composition":{}}`,
		`{"composition":{"root":{"primitive":"","children":[{"slot":"","primitive":""}]}}}`,
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var req ValidateRequest
		if err := json.Unmarshal(data, &req); err != nil {
			return
		}

		// Engine must not panic on any valid JSON input
		_ = engine.Validate(context.Background(), req)
	})
}
