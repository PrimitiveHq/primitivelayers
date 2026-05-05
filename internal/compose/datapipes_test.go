package compose

import (
	"strings"
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
)

func TestIsValidTransformType(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"jmespath", true},
		{"jsonpath", true},
		{"identity", true},
		{"invalid", false},
		{"", false},
		{"JMESPATH", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.want, isValidTransformType(tt.input))
		})
	}
}

func TestCheckDataPipes_InvalidTransformType(t *testing.T) {
	reg := primitives.NewRegistry()
	engine := NewEngine(reg)

	tree := &CompositionTree{
		Root: PrimitiveInstance{
			Primitive:  "a",
			InstanceID: "a1",
		},
		DataPipes: []DataPipe{
			{
				From:      PipeEndpoint{InstanceID: "a1", Port: "out"},
				To:        PipeEndpoint{InstanceID: "a1", Port: "in"},
				Transform: &PipeTransform{Type: "badtype", Expression: "$.x"},
			},
		},
	}

	errs := engine.checkDataPipes(tree)
	found := false
	for _, e := range errs {
		if e.Code == ErrInvalidTransformType {
			found = true
		}
	}
	assert.True(t, found, "Expected ErrInvalidTransformType")
}

func TestCheckDataPipes_ExpressionTooLong(t *testing.T) {
	reg := primitives.NewRegistry()
	engine := NewEngine(reg)

	longExpr := strings.Repeat("x", 1025)
	tree := &CompositionTree{
		Root: PrimitiveInstance{
			Primitive:  "a",
			InstanceID: "a1",
		},
		DataPipes: []DataPipe{
			{
				From:      PipeEndpoint{InstanceID: "a1", Port: "out"},
				To:        PipeEndpoint{InstanceID: "a1", Port: "in"},
				Transform: &PipeTransform{Type: "jmespath", Expression: longExpr},
			},
		},
	}

	errs := engine.checkDataPipes(tree)
	found := false
	for _, e := range errs {
		if e.Code == ErrExpressionTooLong {
			found = true
		}
	}
	assert.True(t, found, "Expected ErrExpressionTooLong")
}

func TestCheckDataPipes_NonExistentFromInstance(t *testing.T) {
	reg := primitives.NewRegistry()
	engine := NewEngine(reg)

	tree := &CompositionTree{
		Root: PrimitiveInstance{
			Primitive:  "a",
			InstanceID: "a1",
		},
		DataPipes: []DataPipe{
			{
				From: PipeEndpoint{InstanceID: "nonexistent", Port: "out"},
				To:   PipeEndpoint{InstanceID: "a1", Port: "in"},
			},
		},
	}

	errs := engine.checkDataPipes(tree)
	found := false
	for _, e := range errs {
		if e.Code == ErrInvalidPipe && strings.Contains(e.Message, "nonexistent") {
			found = true
		}
	}
	assert.True(t, found, "Expected ErrInvalidPipe for missing from instance")
}

func TestCheckDataPipes_NonExistentToInstance(t *testing.T) {
	reg := primitives.NewRegistry()
	engine := NewEngine(reg)

	tree := &CompositionTree{
		Root: PrimitiveInstance{
			Primitive:  "a",
			InstanceID: "a1",
		},
		DataPipes: []DataPipe{
			{
				From: PipeEndpoint{InstanceID: "a1", Port: "out"},
				To:   PipeEndpoint{InstanceID: "missing", Port: "in"},
			},
		},
	}

	errs := engine.checkDataPipes(tree)
	found := false
	for _, e := range errs {
		if e.Code == ErrInvalidPipe && strings.Contains(e.Message, "missing") {
			found = true
		}
	}
	assert.True(t, found, "Expected ErrInvalidPipe for missing to instance")
}

func TestCheckDataPipes_MissingOutputPort(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "src", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "test"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{{Name: "data_out"}},
		},
	})
	reg.Register(&primitives.Primitive{
		ID: "dst", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "test"},
		Schema: primitives.PrimitiveSchema{
			InputPorts: []primitives.Port{{Name: "data_in"}},
		},
	})
	engine := NewEngine(reg)

	tree := &CompositionTree{
		Root: PrimitiveInstance{
			Primitive:  "src",
			InstanceID: "src1",
			Children: []ChildAssignment{
				{Primitive: "dst", InstanceID: "dst1"},
			},
		},
		DataPipes: []DataPipe{
			{
				From: PipeEndpoint{InstanceID: "src1", Port: "wrong_port"},
				To:   PipeEndpoint{InstanceID: "dst1", Port: "data_in"},
			},
		},
	}

	errs := engine.checkDataPipes(tree)
	found := false
	for _, e := range errs {
		if e.Code == ErrInvalidPort && strings.Contains(e.Message, "output port") {
			found = true
		}
	}
	assert.True(t, found, "Expected ErrInvalidPort for missing output port")
}

func TestCheckDataPipes_MissingInputPort(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "src", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "test"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{{Name: "data_out"}},
		},
	})
	reg.Register(&primitives.Primitive{
		ID: "dst", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "test"},
		Schema: primitives.PrimitiveSchema{
			InputPorts: []primitives.Port{{Name: "data_in"}},
		},
	})
	engine := NewEngine(reg)

	tree := &CompositionTree{
		Root: PrimitiveInstance{
			Primitive:  "src",
			InstanceID: "src1",
			Children: []ChildAssignment{
				{Primitive: "dst", InstanceID: "dst1"},
			},
		},
		DataPipes: []DataPipe{
			{
				From: PipeEndpoint{InstanceID: "src1", Port: "data_out"},
				To:   PipeEndpoint{InstanceID: "dst1", Port: "wrong_port"},
			},
		},
	}

	errs := engine.checkDataPipes(tree)
	found := false
	for _, e := range errs {
		if e.Code == ErrInvalidPort && strings.Contains(e.Message, "input port") {
			found = true
		}
	}
	assert.True(t, found, "Expected ErrInvalidPort for missing input port")
}

func TestCheckDataPipes_NilTransform(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "x", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "test"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{{Name: "out"}},
			InputPorts:  []primitives.Port{{Name: "in"}},
		},
	})
	engine := NewEngine(reg)

	tree := &CompositionTree{
		Root: PrimitiveInstance{
			Primitive:  "x",
			InstanceID: "x1",
			Children: []ChildAssignment{
				{Primitive: "x", InstanceID: "x2"},
			},
		},
		DataPipes: []DataPipe{
			{
				From: PipeEndpoint{InstanceID: "x1", Port: "out"},
				To:   PipeEndpoint{InstanceID: "x2", Port: "in"},
			},
		},
	}

	errs := engine.checkDataPipes(tree)
	assert.Empty(t, errs)
}

func TestCheckDataPipes_ValidTransformTypes(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "x", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "test"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{{Name: "out"}},
			InputPorts:  []primitives.Port{{Name: "in"}},
		},
	})
	engine := NewEngine(reg)

	for _, tt := range []string{"jmespath", "jsonpath", "identity"} {
		t.Run(tt, func(t *testing.T) {
			tree := &CompositionTree{
				Root: PrimitiveInstance{
					Primitive:  "x",
					InstanceID: "x1",
					Children: []ChildAssignment{
						{Primitive: "x", InstanceID: "x2"},
					},
				},
				DataPipes: []DataPipe{
					{
						From:      PipeEndpoint{InstanceID: "x1", Port: "out"},
						To:        PipeEndpoint{InstanceID: "x2", Port: "in"},
						Transform: &PipeTransform{Type: tt, Expression: "$.x"},
					},
				},
			}

			errs := engine.checkDataPipes(tree)
			for _, e := range errs {
				assert.NotEqual(t, ErrInvalidTransformType, e.Code)
			}
		})
	}
}
