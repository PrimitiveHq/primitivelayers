// Package lineage implements composition lineage and provenance tracking,
// recording the full lifecycle of every composition including creator identity,
// applied policies, resolved versions, and timestamps. Supports W3C PROV-O
// (JSON-LD) serialization.
package lineage

import (
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"
)

// AgentType identifies the type of actor that created/modified a composition.
type AgentType string

const (
	AgentUser    AgentType = "user"
	AgentSystem  AgentType = "system"
	AgentAI      AgentType = "ai"
	AgentCI      AgentType = "ci"
)

// ActivityType describes the type of provenance activity.
type ActivityType string

const (
	ActivityCreate   ActivityType = "create"
	ActivityValidate ActivityType = "validate"
	ActivityMigrate  ActivityType = "migrate"
	ActivityPromote  ActivityType = "promote"
	ActivityPublish  ActivityType = "publish"
	ActivityRollback ActivityType = "rollback"
)

// ProvenanceRecord tracks a single event in a composition's lifecycle.
type ProvenanceRecord struct {
	ID               string                 `json:"id"`
	CompositionID    string                 `json:"composition_id"`
	Activity         ActivityType           `json:"activity"`
	Agent            Agent                  `json:"agent"`
	Timestamp        time.Time              `json:"timestamp"`
	InputComposition string                 `json:"input_composition,omitempty"`
	OutputSnapshot   string                 `json:"output_snapshot,omitempty"`
	AppliedPolicies  []string               `json:"applied_policies,omitempty"`
	ResolvedVersions map[string]string      `json:"resolved_versions,omitempty"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	ParentID         string                 `json:"parent_id,omitempty"`
}

// Agent identifies who or what performed an activity.
type Agent struct {
	ID   string    `json:"id"`
	Type AgentType `json:"type"`
	Name string    `json:"name,omitempty"`
}

// LineageChain is the full provenance chain for a composition.
type LineageChain struct {
	CompositionID string              `json:"composition_id"`
	Records       []*ProvenanceRecord `json:"records"`
	CreatedAt     time.Time           `json:"created_at"`
	LastActivity  time.Time           `json:"last_activity"`
}

// Store manages provenance records.
type Store struct {
	mu      sync.RWMutex
	records map[string][]*ProvenanceRecord // key: composition_id
}

// NewStore creates a new lineage store.
func NewStore() *Store {
	return &Store{
		records: make(map[string][]*ProvenanceRecord),
	}
}

// Record adds a new provenance record.
func (s *Store) Record(record *ProvenanceRecord) error {
	if record.CompositionID == "" {
		return fmt.Errorf("composition_id is required")
	}
	if record.ID == "" {
		record.ID = fmt.Sprintf("prov_%s_%d", record.CompositionID, time.Now().UnixNano())
	}
	if record.Timestamp.IsZero() {
		record.Timestamp = time.Now().UTC()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	records := s.records[record.CompositionID]
	if len(records) > 0 {
		record.ParentID = records[len(records)-1].ID
	}

	s.records[record.CompositionID] = append(s.records[record.CompositionID], record)
	return nil
}

// GetChain returns the full provenance chain for a composition.
func (s *Store) GetChain(compositionID string) (*LineageChain, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	records, ok := s.records[compositionID]
	if !ok || len(records) == 0 {
		return nil, fmt.Errorf("no lineage found for composition: %s", compositionID)
	}

	chain := &LineageChain{
		CompositionID: compositionID,
		Records:       make([]*ProvenanceRecord, len(records)),
		CreatedAt:     records[0].Timestamp,
		LastActivity:  records[len(records)-1].Timestamp,
	}
	copy(chain.Records, records)
	return chain, nil
}

// QueryByAgent returns all provenance records created by a specific agent.
func (s *Store) QueryByAgent(agentID string) []*ProvenanceRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*ProvenanceRecord
	for _, records := range s.records {
		for _, r := range records {
			if r.Agent.ID == agentID {
				result = append(result, r)
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.Before(result[j].Timestamp)
	})
	return result
}

// QueryByTimeRange returns provenance records within a time range.
func (s *Store) QueryByTimeRange(start, end time.Time) []*ProvenanceRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*ProvenanceRecord
	for _, records := range s.records {
		for _, r := range records {
			if (r.Timestamp.Equal(start) || r.Timestamp.After(start)) &&
				(r.Timestamp.Equal(end) || r.Timestamp.Before(end)) {
				result = append(result, r)
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.Before(result[j].Timestamp)
	})
	return result
}

// QueryByActivity returns provenance records matching an activity type.
func (s *Store) QueryByActivity(activity ActivityType) []*ProvenanceRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*ProvenanceRecord
	for _, records := range s.records {
		for _, r := range records {
			if r.Activity == activity {
				result = append(result, r)
			}
		}
	}
	return result
}

// ListCompositions returns all composition IDs with lineage data.
func (s *Store) ListCompositions() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := make([]string, 0, len(s.records))
	for id := range s.records {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// ExportPROVO exports the lineage chain as W3C PROV-O JSON-LD.
func ExportPROVO(chain *LineageChain) ([]byte, error) {
	provDoc := map[string]interface{}{
		"@context": map[string]interface{}{
			"prov":  "http://www.w3.org/ns/prov#",
			"xsd":   "http://www.w3.org/2001/XMLSchema#",
			"pl":    "http://primitivelayers.dev/ns/",
			"@base": "http://primitivelayers.dev/lineage/",
		},
		"@graph": buildPROVGraph(chain),
	}

	return json.MarshalIndent(provDoc, "", "  ")
}

func buildPROVGraph(chain *LineageChain) []interface{} {
	var graph []interface{}

	// Entity for the composition
	graph = append(graph, map[string]interface{}{
		"@id":    fmt.Sprintf("pl:composition/%s", chain.CompositionID),
		"@type":  "prov:Entity",
		"pl:compositionId": chain.CompositionID,
	})

	for _, record := range chain.Records {
		// Activity
		activity := map[string]interface{}{
			"@id":   fmt.Sprintf("pl:activity/%s", record.ID),
			"@type": "prov:Activity",
			"prov:startedAtTime": map[string]interface{}{
				"@value": record.Timestamp.Format(time.RFC3339),
				"@type":  "xsd:dateTime",
			},
			"pl:activityType": string(record.Activity),
		}

		if record.InputComposition != "" {
			activity["prov:used"] = map[string]string{
				"@id": fmt.Sprintf("pl:composition/%s", record.InputComposition),
			}
		}

		graph = append(graph, activity)

		// Agent
		agent := map[string]interface{}{
			"@id":         fmt.Sprintf("pl:agent/%s", record.Agent.ID),
			"@type":       "prov:Agent",
			"pl:agentType": string(record.Agent.Type),
		}
		if record.Agent.Name != "" {
			agent["prov:label"] = record.Agent.Name
		}
		graph = append(graph, agent)

		// Association
		graph = append(graph, map[string]interface{}{
			"@type":     "prov:Association",
			"prov:agent":    map[string]string{"@id": fmt.Sprintf("pl:agent/%s", record.Agent.ID)},
			"prov:activity": map[string]string{"@id": fmt.Sprintf("pl:activity/%s", record.ID)},
		})

		// Generation (output)
		if record.OutputSnapshot != "" {
			graph = append(graph, map[string]interface{}{
				"@id":   fmt.Sprintf("pl:snapshot/%s", record.OutputSnapshot),
				"@type": "prov:Entity",
				"prov:wasGeneratedBy": map[string]string{
					"@id": fmt.Sprintf("pl:activity/%s", record.ID),
				},
			})
		}
	}

	return graph
}

// ExportProvJSON exports lineage in a simpler prov-json format.
func ExportProvJSON(chain *LineageChain) ([]byte, error) {
	doc := map[string]interface{}{
		"entity":              map[string]interface{}{},
		"activity":            map[string]interface{}{},
		"agent":               map[string]interface{}{},
		"wasGeneratedBy":      map[string]interface{}{},
		"used":                map[string]interface{}{},
		"wasAssociatedWith":   map[string]interface{}{},
	}

	entities := doc["entity"].(map[string]interface{})
	activities := doc["activity"].(map[string]interface{})
	agents := doc["agent"].(map[string]interface{})
	associations := doc["wasAssociatedWith"].(map[string]interface{})

	entities[fmt.Sprintf("pl:composition/%s", chain.CompositionID)] = map[string]interface{}{
		"pl:compositionId": chain.CompositionID,
	}

	for _, record := range chain.Records {
		actID := fmt.Sprintf("pl:activity/%s", record.ID)
		activities[actID] = map[string]interface{}{
			"prov:startTime":  record.Timestamp.Format(time.RFC3339),
			"pl:activityType": string(record.Activity),
		}

		agentID := fmt.Sprintf("pl:agent/%s", record.Agent.ID)
		agents[agentID] = map[string]interface{}{
			"pl:agentType": string(record.Agent.Type),
		}

		associations[fmt.Sprintf("assoc_%s", record.ID)] = map[string]interface{}{
			"prov:activity": actID,
			"prov:agent":    agentID,
		}
	}

	return json.MarshalIndent(doc, "", "  ")
}
