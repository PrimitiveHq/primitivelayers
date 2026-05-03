package lineage

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStore(t *testing.T) {
	s := NewStore()
	assert.NotNil(t, s)
	assert.Empty(t, s.ListCompositions())
}

func TestRecord(t *testing.T) {
	s := NewStore()
	err := s.Record(&ProvenanceRecord{
		CompositionID: "comp-1",
		Activity:      ActivityCreate,
		Agent:         Agent{ID: "user-1", Type: AgentUser, Name: "Alice"},
	})
	require.NoError(t, err)

	chain, err := s.GetChain("comp-1")
	require.NoError(t, err)
	assert.Len(t, chain.Records, 1)
	assert.Equal(t, ActivityCreate, chain.Records[0].Activity)
}

func TestRecord_ParentChaining(t *testing.T) {
	s := NewStore()
	s.Record(&ProvenanceRecord{
		CompositionID: "comp-1",
		Activity:      ActivityCreate,
		Agent:         Agent{ID: "user-1", Type: AgentUser},
	})
	s.Record(&ProvenanceRecord{
		CompositionID: "comp-1",
		Activity:      ActivityValidate,
		Agent:         Agent{ID: "ci-1", Type: AgentCI},
	})

	chain, _ := s.GetChain("comp-1")
	assert.Len(t, chain.Records, 2)
	assert.NotEmpty(t, chain.Records[1].ParentID)
	assert.Equal(t, chain.Records[0].ID, chain.Records[1].ParentID)
}

func TestRecord_MissingCompositionID(t *testing.T) {
	s := NewStore()
	err := s.Record(&ProvenanceRecord{Activity: ActivityCreate})
	assert.Error(t, err)
}

func TestGetChain_NotFound(t *testing.T) {
	s := NewStore()
	_, err := s.GetChain("nonexistent")
	assert.Error(t, err)
}

func TestQueryByAgent(t *testing.T) {
	s := NewStore()
	s.Record(&ProvenanceRecord{
		CompositionID: "comp-1",
		Activity:      ActivityCreate,
		Agent:         Agent{ID: "user-1", Type: AgentUser},
	})
	s.Record(&ProvenanceRecord{
		CompositionID: "comp-2",
		Activity:      ActivityCreate,
		Agent:         Agent{ID: "user-2", Type: AgentUser},
	})
	s.Record(&ProvenanceRecord{
		CompositionID: "comp-3",
		Activity:      ActivityValidate,
		Agent:         Agent{ID: "user-1", Type: AgentUser},
	})

	results := s.QueryByAgent("user-1")
	assert.Len(t, results, 2)
}

func TestQueryByTimeRange(t *testing.T) {
	s := NewStore()
	now := time.Now()

	s.Record(&ProvenanceRecord{
		CompositionID: "comp-1",
		Activity:      ActivityCreate,
		Agent:         Agent{ID: "u1", Type: AgentUser},
		Timestamp:     now.Add(-2 * time.Hour),
	})
	s.Record(&ProvenanceRecord{
		CompositionID: "comp-2",
		Activity:      ActivityCreate,
		Agent:         Agent{ID: "u1", Type: AgentUser},
		Timestamp:     now.Add(-30 * time.Minute),
	})

	results := s.QueryByTimeRange(now.Add(-1*time.Hour), now)
	assert.Len(t, results, 1)
}

func TestQueryByActivity(t *testing.T) {
	s := NewStore()
	s.Record(&ProvenanceRecord{
		CompositionID: "comp-1",
		Activity:      ActivityCreate,
		Agent:         Agent{ID: "u1", Type: AgentUser},
	})
	s.Record(&ProvenanceRecord{
		CompositionID: "comp-1",
		Activity:      ActivityValidate,
		Agent:         Agent{ID: "ci", Type: AgentCI},
	})

	creates := s.QueryByActivity(ActivityCreate)
	assert.Len(t, creates, 1)
}

func TestExportPROVO(t *testing.T) {
	chain := &LineageChain{
		CompositionID: "comp-1",
		Records: []*ProvenanceRecord{
			{
				ID:            "prov-1",
				CompositionID: "comp-1",
				Activity:      ActivityCreate,
				Agent:         Agent{ID: "user-1", Type: AgentUser, Name: "Alice"},
				Timestamp:     time.Now(),
			},
		},
	}

	data, err := ExportPROVO(chain)
	require.NoError(t, err)
	assert.Contains(t, string(data), "prov:Activity")
	assert.Contains(t, string(data), "prov:Agent")
	assert.Contains(t, string(data), "pl:composition/comp-1")
}

func TestExportProvJSON(t *testing.T) {
	chain := &LineageChain{
		CompositionID: "comp-1",
		Records: []*ProvenanceRecord{
			{
				ID:            "prov-1",
				CompositionID: "comp-1",
				Activity:      ActivityCreate,
				Agent:         Agent{ID: "user-1", Type: AgentUser},
				Timestamp:     time.Now(),
			},
		},
	}

	data, err := ExportProvJSON(chain)
	require.NoError(t, err)
	assert.Contains(t, string(data), "entity")
	assert.Contains(t, string(data), "activity")
	assert.Contains(t, string(data), "agent")
}
