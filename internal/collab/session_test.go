package collab

import (
	"encoding/json"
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
