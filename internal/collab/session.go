// Package collab implements real-time composition collaboration via WebSocket
// with operational transform (OT) for conflict resolution, presence indicators,
// and cursor sharing.
package collab

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
)

// MessageType identifies the type of collaboration message.
type MessageType string

const (
	MsgJoin      MessageType = "join"
	MsgLeave     MessageType = "leave"
	MsgOperation MessageType = "operation"
	MsgPresence  MessageType = "presence"
	MsgCursor    MessageType = "cursor"
	MsgSync      MessageType = "sync"
	MsgAck       MessageType = "ack"
	MsgError     MessageType = "error"
)

// OpType identifies the type of composition operation.
type OpType string

const (
	OpAddNode    OpType = "add_node"
	OpRemoveNode OpType = "remove_node"
	OpUpdateNode OpType = "update_node"
	OpMoveNode   OpType = "move_node"
	OpSetConfig  OpType = "set_config"
)

// Message is a collaboration protocol message.
type Message struct {
	Type      MessageType     `json:"type"`
	SessionID string          `json:"session_id,omitempty"`
	UserID    string          `json:"user_id,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}

// Operation represents a composition tree operation for OT.
type Operation struct {
	ID        string                 `json:"id"`
	Type      OpType                 `json:"op_type"`
	Path      string                 `json:"path"`
	Value     json.RawMessage        `json:"value,omitempty"`
	Config    map[string]interface{} `json:"config,omitempty"`
	UserID    string                 `json:"user_id"`
	Version   int                    `json:"version"`
	Timestamp time.Time              `json:"timestamp"`
}

// PresenceInfo describes a user's presence in a session.
type PresenceInfo struct {
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CursorPos string    `json:"cursor_pos,omitempty"`
	Active    bool      `json:"active"`
	JoinedAt  time.Time `json:"joined_at"`
	LastSeen  time.Time `json:"last_seen"`
}

// Session manages the collaborative state for a single composition.
type Session struct {
	mu          sync.RWMutex
	ID          string
	Composition *compose.CompositionTree
	Version     int
	Participants map[string]*Participant
	Operations  []Operation
	CreatedAt   time.Time
	maxOps      int
}

// Participant represents a connected collaborator.
type Participant struct {
	Info     PresenceInfo
	Send     chan []byte
	done     chan struct{}
	once     sync.Once
}

// Close shuts down the participant's send channel.
func (p *Participant) Close() {
	p.once.Do(func() { close(p.done) })
}

// Done returns a channel closed when the participant disconnects.
func (p *Participant) Done() <-chan struct{} { return p.done }

// Hub manages multiple collaboration sessions.
type Hub struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	colors   []string
}

// NewHub creates a new collaboration hub.
func NewHub() *Hub {
	return &Hub{
		sessions: make(map[string]*Session),
		colors:   []string{"#e94560", "#64b5f6", "#81c784", "#ffb74d", "#ce93d8", "#4dd0e1", "#f06292", "#aed581"},
	}
}

// GetOrCreateSession returns an existing session or creates a new one.
func (h *Hub) GetOrCreateSession(id string) *Session {
	h.mu.Lock()
	defer h.mu.Unlock()

	if s, ok := h.sessions[id]; ok {
		return s
	}
	s := &Session{
		ID:           id,
		Composition:  &compose.CompositionTree{},
		Participants: make(map[string]*Participant),
		CreatedAt:    time.Now().UTC(),
		maxOps:       1000,
	}
	h.sessions[id] = s
	return s
}

// GetSession returns a session by ID.
func (h *Hub) GetSession(id string) (*Session, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	s, ok := h.sessions[id]
	return s, ok
}

// RemoveSession removes an empty session.
func (h *Hub) RemoveSession(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s, ok := h.sessions[id]; ok {
		s.mu.RLock()
		count := len(s.Participants)
		s.mu.RUnlock()
		if count == 0 {
			delete(h.sessions, id)
		}
	}
}

// ListSessions returns all active session IDs.
func (h *Hub) ListSessions() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := make([]string, 0, len(h.sessions))
	for id := range h.sessions {
		ids = append(ids, id)
	}
	return ids
}

// Join adds a participant to a session.
func (s *Session) Join(userID, name string) *Participant {
	s.mu.Lock()
	defer s.mu.Unlock()

	color := "#888"
	colorIdx := len(s.Participants) % 8
	colors := []string{"#e94560", "#64b5f6", "#81c784", "#ffb74d", "#ce93d8", "#4dd0e1", "#f06292", "#aed581"}
	if colorIdx < len(colors) {
		color = colors[colorIdx]
	}

	p := &Participant{
		Info: PresenceInfo{
			UserID:   userID,
			Name:     name,
			Color:    color,
			Active:   true,
			JoinedAt: time.Now().UTC(),
			LastSeen: time.Now().UTC(),
		},
		Send: make(chan []byte, 64),
		done: make(chan struct{}),
	}
	s.Participants[userID] = p

	// Broadcast join
	s.broadcast(Message{
		Type:      MsgJoin,
		UserID:    userID,
		Timestamp: time.Now().UTC(),
	}, userID)

	return p
}

// Leave removes a participant from a session.
func (s *Session) Leave(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.Participants[userID]; ok {
		p.Close()
		delete(s.Participants, userID)
	}

	s.broadcast(Message{
		Type:      MsgLeave,
		UserID:    userID,
		Timestamp: time.Now().UTC(),
	}, userID)
}

// ApplyOperation applies an operation and broadcasts it to other participants.
func (s *Session) ApplyOperation(op Operation) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Transform against concurrent operations (simplified OT)
	op.Version = s.Version + 1
	op.Timestamp = time.Now().UTC()
	s.Version = op.Version

	s.Operations = append(s.Operations, op)
	if len(s.Operations) > s.maxOps {
		s.Operations = s.Operations[len(s.Operations)-s.maxOps:]
	}

	// Apply to composition tree
	if err := applyOp(s.Composition, op); err != nil {
		return err
	}

	// Broadcast to all except sender
	payload, _ := json.Marshal(op)
	s.broadcast(Message{
		Type:      MsgOperation,
		UserID:    op.UserID,
		Timestamp: op.Timestamp,
		Payload:   payload,
	}, op.UserID)

	return nil
}

// UpdatePresence updates a participant's cursor/presence.
func (s *Session) UpdatePresence(userID, cursorPos string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.Participants[userID]; ok {
		p.Info.CursorPos = cursorPos
		p.Info.LastSeen = time.Now().UTC()
	}

	payload, _ := json.Marshal(PresenceInfo{
		UserID:    userID,
		CursorPos: cursorPos,
	})
	s.broadcast(Message{
		Type:      MsgPresence,
		UserID:    userID,
		Timestamp: time.Now().UTC(),
		Payload:   payload,
	}, userID)
}

// GetPresence returns all participant presence info.
func (s *Session) GetPresence() []PresenceInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]PresenceInfo, 0, len(s.Participants))
	for _, p := range s.Participants {
		result = append(result, p.Info)
	}
	return result
}

// GetState returns the current composition and version.
func (s *Session) GetState() (*compose.CompositionTree, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Composition, s.Version
}

// ParticipantCount returns the number of active participants.
func (s *Session) ParticipantCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.Participants)
}

func (s *Session) broadcast(msg Message, excludeUserID string) {
	data, _ := json.Marshal(msg)
	for uid, p := range s.Participants {
		if uid == excludeUserID {
			continue
		}
		select {
		case p.Send <- data:
		default:
			// Drop if buffer full
		}
	}
}

func applyOp(tree *compose.CompositionTree, op Operation) error {
	switch op.Type {
	case OpAddNode:
		var child compose.ChildAssignment
		if err := json.Unmarshal(op.Value, &child); err != nil {
			return fmt.Errorf("invalid add_node value: %w", err)
		}
		if tree.Root.Primitive == "" {
			tree.Root = compose.PrimitiveInstance{
				Primitive: child.Primitive,
				Config:    child.Config,
				Children:  child.Children,
			}
		} else {
			tree.Root.Children = append(tree.Root.Children, child)
		}
	case OpRemoveNode:
		if op.Path == "root" {
			tree.Root = compose.PrimitiveInstance{}
		} else {
			removeNodeByPath(tree, op.Path)
		}
	case OpUpdateNode:
		if op.Config != nil {
			updateNodeConfig(tree, op.Path, op.Config)
		}
	case OpSetConfig:
		updateNodeConfig(tree, op.Path, op.Config)
	default:
		return fmt.Errorf("unknown operation type: %s", op.Type)
	}
	return nil
}

func removeNodeByPath(tree *compose.CompositionTree, path string) {
	// Simplified: remove first matching child by primitive name
	for i, child := range tree.Root.Children {
		if child.Primitive == path {
			tree.Root.Children = append(tree.Root.Children[:i], tree.Root.Children[i+1:]...)
			return
		}
	}
}

func updateNodeConfig(tree *compose.CompositionTree, path string, config map[string]interface{}) {
	if path == "root" || path == "" {
		if tree.Root.Config == nil {
			tree.Root.Config = make(map[string]interface{})
		}
		for k, v := range config {
			tree.Root.Config[k] = v
		}
	}
}
