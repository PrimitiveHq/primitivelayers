package streaming

import (
	"context"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
)

func setupTestRegistry() *primitives.Registry {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "layout"},
		Schema: primitives.PrimitiveSchema{
			Slots: []primitives.SlotDeclaration{{Name: "content"}},
		},
	})
	reg.Register(&primitives.Primitive{
		ID:      "card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display"},
	})
	return reg
}

func TestNewStreamingValidator(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	assert.NotNil(t, sv)
}

func TestValidateStream_EmitsEvents(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
			Children: []compose.ChildAssignment{
				{Slot: "content", Primitive: "card", InstanceID: "card-1"},
			},
		},
	}

	events := make(chan ValidationEvent, 100)
	go sv.ValidateStream(context.Background(), compose.ValidateRequest{Composition: tree}, events)

	var collected []ValidationEvent
	for e := range events {
		collected = append(collected, e)
	}

	assert.True(t, len(collected) >= 3, "Expected at least 3 events, got %d", len(collected))

	// Should start with validation:start
	assert.Equal(t, EventStart, collected[0].Type)

	// Should end with validation:complete
	last := collected[len(collected)-1]
	assert.Equal(t, EventComplete, last.Type)
	assert.NotNil(t, last.Valid)
}

func TestValidateStream_Progress(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
		},
	}

	events := make(chan ValidationEvent, 100)
	go sv.ValidateStream(context.Background(), compose.ValidateRequest{Composition: tree}, events)

	var lastProgress float64
	for e := range events {
		if e.Progress > 0 {
			lastProgress = e.Progress
		}
	}

	assert.Equal(t, 1.0, lastProgress)
}

func TestValidateStream_Cancellation(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	events := make(chan ValidationEvent, 100)
	go sv.ValidateStream(ctx, compose.ValidateRequest{
		Composition: compose.CompositionTree{
			Root: compose.PrimitiveInstance{Primitive: "grid"},
		},
	}, events)

	var collected []ValidationEvent
	for e := range events {
		collected = append(collected, e)
	}

	// Should still get start and complete events
	assert.True(t, len(collected) >= 1)
}

func TestValidateStream_WithDataPipes(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
			Children: []compose.ChildAssignment{
				{Slot: "content", Primitive: "card", InstanceID: "card-1"},
			},
		},
		DataPipes: []compose.DataPipe{
			{
				From: compose.PipeEndpoint{InstanceID: "card-1", Port: "output"},
				To:   compose.PipeEndpoint{InstanceID: "grid-1", Port: "input"},
			},
		},
	}

	events := make(chan ValidationEvent, 100)
	go sv.ValidateStream(context.Background(), compose.ValidateRequest{Composition: tree}, events)

	pipeChecked := false
	for e := range events {
		if e.Type == EventPipeChecked {
			pipeChecked = true
		}
	}
	assert.True(t, pipeChecked)
}

func TestCountNodes(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "grid",
			Children: []compose.ChildAssignment{
				{Primitive: "card"},
				{Primitive: "card", Children: []compose.ChildAssignment{
					{Primitive: "button"},
				}},
			},
		},
	}
	assert.Equal(t, 4, countNodes(tree))
}
