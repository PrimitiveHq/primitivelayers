package collab

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSession_JoinLeave(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test-session")

	p := session.Join("user1", "Alice")
	require.NotNil(t, p)
	assert.Equal(t, 1, session.ParticipantCount())

	session.Join("user2", "Bob")
	assert.Equal(t, 2, session.ParticipantCount())

	session.Leave("user1")
	assert.Equal(t, 1, session.ParticipantCount())

	session.Leave("user2")
	assert.Equal(t, 0, session.ParticipantCount())
}

func TestSession_ApplyOperation(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test-op")
	session.Join("user1", "Alice")

	child, _ := json.Marshal(map[string]interface{}{
		"slot":      "default",
		"primitive": "button",
		"config":    map[string]interface{}{"label": "Click"},
	})
	op := Operation{
		ID:     "op1",
		Type:   OpAddNode,
		Path:   "root",
		Value:  child,
		UserID: "user1",
	}
	err := session.ApplyOperation(op)
	require.NoError(t, err)

	tree, version := session.GetState()
	assert.Equal(t, 1, version)
	assert.Equal(t, "button", tree.Root.Primitive)
}

func TestSession_Presence(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test-presence")
	session.Join("user1", "Alice")

	session.UpdatePresence("user1", "root.children.0")
	presence := session.GetPresence()
	assert.Len(t, presence, 1)
	assert.Equal(t, "root.children.0", presence[0].CursorPos)
}

func TestHub_Sessions(t *testing.T) {
	hub := NewHub()
	hub.GetOrCreateSession("s1")
	hub.GetOrCreateSession("s2")

	ids := hub.ListSessions()
	assert.Len(t, ids, 2)

	hub.RemoveSession("s1")
	ids = hub.ListSessions()
	assert.Len(t, ids, 1)
}

// --- applyOp tests ---

func TestApplyOp_RemoveNode_Root(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	session.Join("user1", "Alice")

	// Add a node first
	child, _ := json.Marshal(map[string]interface{}{
		"slot": "default", "primitive": "button",
	})
	require.NoError(t, session.ApplyOperation(Operation{
		ID: "op1", Type: OpAddNode, Value: child, UserID: "user1",
	}))

	tree, _ := session.GetState()
	assert.Equal(t, "button", tree.Root.Primitive)

	// Remove root
	require.NoError(t, session.ApplyOperation(Operation{
		ID: "op2", Type: OpRemoveNode, Path: "root", UserID: "user1",
	}))

	tree, _ = session.GetState()
	assert.Equal(t, "", tree.Root.Primitive)
}

func TestApplyOp_RemoveNode_ByPath(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	session.Join("user1", "Alice")

	// Set root
	child, _ := json.Marshal(map[string]interface{}{
		"slot": "default", "primitive": "layout",
	})
	session.ApplyOperation(Operation{ID: "op1", Type: OpAddNode, Value: child, UserID: "user1"})

	// Add children
	child2, _ := json.Marshal(map[string]interface{}{
		"slot": "default", "primitive": "card",
	})
	session.ApplyOperation(Operation{ID: "op2", Type: OpAddNode, Value: child2, UserID: "user1"})
	child3, _ := json.Marshal(map[string]interface{}{
		"slot": "default", "primitive": "button",
	})
	session.ApplyOperation(Operation{ID: "op3", Type: OpAddNode, Value: child3, UserID: "user1"})

	tree, _ := session.GetState()
	assert.Len(t, tree.Root.Children, 2)

	// Remove "card" by path
	session.ApplyOperation(Operation{ID: "op4", Type: OpRemoveNode, Path: "card", UserID: "user1"})
	tree, _ = session.GetState()
	assert.Len(t, tree.Root.Children, 1)
	assert.Equal(t, "button", tree.Root.Children[0].Primitive)
}

func TestApplyOp_RemoveNode_NonExistent(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	session.Join("user1", "Alice")

	child, _ := json.Marshal(map[string]interface{}{"slot": "default", "primitive": "layout"})
	session.ApplyOperation(Operation{ID: "op1", Type: OpAddNode, Value: child, UserID: "user1"})

	// Remove non-existent child: should not error
	err := session.ApplyOperation(Operation{ID: "op2", Type: OpRemoveNode, Path: "nonexistent", UserID: "user1"})
	assert.NoError(t, err)
}

func TestApplyOp_UpdateConfig_Root(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	session.Join("user1", "Alice")

	child, _ := json.Marshal(map[string]interface{}{"slot": "default", "primitive": "grid"})
	session.ApplyOperation(Operation{ID: "op1", Type: OpAddNode, Value: child, UserID: "user1"})

	// Update root config
	err := session.ApplyOperation(Operation{
		ID:     "op2",
		Type:   OpUpdateNode,
		Path:   "root",
		Config: map[string]interface{}{"columns": 3},
		UserID: "user1",
	})
	require.NoError(t, err)

	tree, _ := session.GetState()
	assert.Equal(t, 3, tree.Root.Config["columns"])
}

func TestApplyOp_SetConfig(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	session.Join("user1", "Alice")

	child, _ := json.Marshal(map[string]interface{}{"slot": "default", "primitive": "layout"})
	session.ApplyOperation(Operation{ID: "op1", Type: OpAddNode, Value: child, UserID: "user1"})

	err := session.ApplyOperation(Operation{
		ID:     "op2",
		Type:   OpSetConfig,
		Path:   "root",
		Config: map[string]interface{}{"theme": "dark"},
		UserID: "user1",
	})
	require.NoError(t, err)

	tree, _ := session.GetState()
	assert.Equal(t, "dark", tree.Root.Config["theme"])
}

func TestApplyOp_UnknownType(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	session.Join("user1", "Alice")

	err := session.ApplyOperation(Operation{
		ID:     "op1",
		Type:   "invalid_op",
		UserID: "user1",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown operation type")
}

// --- GetSession tests ---

func TestHub_GetSession_Existing(t *testing.T) {
	hub := NewHub()
	hub.GetOrCreateSession("s1")

	session, ok := hub.GetSession("s1")
	assert.True(t, ok)
	assert.Equal(t, "s1", session.ID)
}

func TestHub_GetSession_NonExisting(t *testing.T) {
	hub := NewHub()
	_, ok := hub.GetSession("nonexistent")
	assert.False(t, ok)
}

// --- Done channel tests ---

func TestParticipant_Done(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	p := session.Join("user1", "Alice")

	// Done channel should not be closed initially
	select {
	case <-p.Done():
		t.Fatal("Done channel should not be closed yet")
	default:
		// expected
	}

	// Close participant
	p.Close()

	// Done channel should be closed now
	select {
	case <-p.Done():
		// expected
	default:
		t.Fatal("Done channel should be closed")
	}

	// Double close should not panic
	p.Close()
}

// --- Concurrent operations tests ---

func TestSession_ConcurrentOperations(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	session.Join("user1", "Alice")
	session.Join("user2", "Bob")

	child, _ := json.Marshal(map[string]interface{}{"slot": "default", "primitive": "layout"})
	session.ApplyOperation(Operation{ID: "init", Type: OpAddNode, Value: child, UserID: "user1"})

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(idx int) {
			op := Operation{
				ID:     fmt.Sprintf("op-%d", idx),
				Type:   OpSetConfig,
				Path:   "root",
				Config: map[string]interface{}{fmt.Sprintf("key-%d", idx): idx},
				UserID: "user1",
			}
			session.ApplyOperation(op)
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	_, version := session.GetState()
	assert.Equal(t, 11, version) // 1 add + 10 concurrent = 11
}

// --- Version tracking tests ---

func TestSession_VersionIncrement(t *testing.T) {
	hub := NewHub()
	session := hub.GetOrCreateSession("test")
	session.Join("user1", "Alice")

	child, _ := json.Marshal(map[string]interface{}{"slot": "default", "primitive": "btn"})
	session.ApplyOperation(Operation{ID: "op1", Type: OpAddNode, Value: child, UserID: "user1"})

	_, v1 := session.GetState()
	assert.Equal(t, 1, v1)

	session.ApplyOperation(Operation{
		ID: "op2", Type: OpSetConfig, Path: "root",
		Config: map[string]interface{}{"x": 1}, UserID: "user1",
	})

	_, v2 := session.GetState()
	assert.Equal(t, 2, v2)
}
