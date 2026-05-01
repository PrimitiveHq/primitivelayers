package registry

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

func TestDetectBreakingChanges_NoChanges(t *testing.T) {
	old := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"title": {Type: "string"},
			},
			Required: []string{"title"},
		},
		Output: model.OutputSchema{
			Properties: map[string]model.SchemaProperty{
				"result": {Type: "number"},
			},
			Events: []string{"onClick"},
		},
	}
	new := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"title": {Type: "string"},
			},
			Required: []string{"title"},
		},
		Output: model.OutputSchema{
			Properties: map[string]model.SchemaProperty{
				"result": {Type: "number"},
			},
			Events: []string{"onClick"},
		},
	}

	changes := DetectBreakingChanges(old, new)
	assert.Empty(t, changes)
}

func TestDetectBreakingChanges_RemovedProperty(t *testing.T) {
	old := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"title": {Type: "string"},
				"color": {Type: "string"},
			},
		},
	}
	new := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"title": {Type: "string"},
			},
		},
	}

	changes := DetectBreakingChanges(old, new)
	require.Len(t, changes, 1)
	assert.Equal(t, BreakingRemoved, changes[0].Type)
}

func TestDetectBreakingChanges_TypeChanged(t *testing.T) {
	old := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"count": {Type: "integer"},
			},
		},
	}
	new := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"count": {Type: "string"},
			},
		},
	}

	changes := DetectBreakingChanges(old, new)
	require.Len(t, changes, 1)
	assert.Equal(t, BreakingTypeChanged, changes[0].Type)
}

func TestDetectBreakingChanges_NewRequired(t *testing.T) {
	old := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"title": {Type: "string"},
			},
			Required: []string{},
		},
	}
	new := &model.Primitive{
		Input: model.InputSchema{
			Properties: map[string]model.SchemaProperty{
				"title": {Type: "string"},
			},
			Required: []string{"title"},
		},
	}

	changes := DetectBreakingChanges(old, new)
	require.Len(t, changes, 1)
	assert.Equal(t, BreakingRequiredAdded, changes[0].Type)
}

func TestDetectBreakingChanges_RemovedEvent(t *testing.T) {
	old := &model.Primitive{
		Output: model.OutputSchema{
			Events: []string{"onClick", "onHover"},
		},
	}
	new := &model.Primitive{
		Output: model.OutputSchema{
			Events: []string{"onClick"},
		},
	}

	changes := DetectBreakingChanges(old, new)
	require.Len(t, changes, 1)
	assert.Equal(t, BreakingRemoved, changes[0].Type)
}
