package collab

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRouter() (*Hub, http.Handler) {
	hub := NewHub()
	return hub, Handler(hub)
}

func TestHandler_ListSessions_Empty(t *testing.T) {
	_, router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/sessions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	json.NewDecoder(w.Body).Decode(&body)
	assert.Equal(t, float64(0), body["count"])
}

func TestHandler_JoinSession(t *testing.T) {
	_, router := newTestRouter()
	body, _ := json.Marshal(map[string]string{"user_id": "alice", "name": "Alice"})
	req := httptest.NewRequest(http.MethodPost, "/sessions/s1/join", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, "s1", resp["session_id"])
	assert.NotNil(t, resp["version"])
	assert.NotNil(t, resp["presence"])
}

func TestHandler_JoinSession_InvalidJSON(t *testing.T) {
	_, router := newTestRouter()
	req := httptest.NewRequest(http.MethodPost, "/sessions/s1/join", bytes.NewReader([]byte("not json")))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandler_JoinSession_MissingUserID(t *testing.T) {
	_, router := newTestRouter()
	body, _ := json.Marshal(map[string]string{"name": "Alice"})
	req := httptest.NewRequest(http.MethodPost, "/sessions/s1/join", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "user_id is required")
}

func TestHandler_Operation_AddNode(t *testing.T) {
	hub, router := newTestRouter()

	// Join first to create session
	session := hub.GetOrCreateSession("s1")
	session.Join("alice", "Alice")

	child, _ := json.Marshal(map[string]interface{}{
		"slot": "default", "primitive": "button",
	})
	op := Operation{
		ID: "op1", Type: OpAddNode, Path: "root",
		Value: child, UserID: "alice",
	}
	body, _ := json.Marshal(op)
	req := httptest.NewRequest(http.MethodPost, "/sessions/s1/op", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, "applied", resp["status"])
}

func TestHandler_Operation_SessionNotFound(t *testing.T) {
	_, router := newTestRouter()
	body, _ := json.Marshal(Operation{ID: "op1", Type: OpAddNode})
	req := httptest.NewRequest(http.MethodPost, "/sessions/nonexistent/op", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandler_Operation_InvalidJSON(t *testing.T) {
	hub, router := newTestRouter()
	hub.GetOrCreateSession("s1")

	req := httptest.NewRequest(http.MethodPost, "/sessions/s1/op", bytes.NewReader([]byte("bad")))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandler_GetState(t *testing.T) {
	hub, router := newTestRouter()
	session := hub.GetOrCreateSession("s1")
	session.Join("alice", "Alice")

	req := httptest.NewRequest(http.MethodGet, "/sessions/s1/state", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, "s1", resp["session_id"])
	assert.Equal(t, float64(1), resp["participants"])
}

func TestHandler_GetState_SessionNotFound(t *testing.T) {
	_, router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/sessions/nonexistent/state", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandler_LeaveSession(t *testing.T) {
	hub, router := newTestRouter()
	session := hub.GetOrCreateSession("s1")
	session.Join("alice", "Alice")
	session.Join("bob", "Bob")

	body, _ := json.Marshal(map[string]string{"user_id": "alice"})
	req := httptest.NewRequest(http.MethodPost, "/sessions/s1/leave", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, session.ParticipantCount())
}

func TestHandler_LeaveSession_NotFound(t *testing.T) {
	_, router := newTestRouter()
	body, _ := json.Marshal(map[string]string{"user_id": "alice"})
	req := httptest.NewRequest(http.MethodPost, "/sessions/nonexistent/leave", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandler_PresenceUpdate(t *testing.T) {
	hub, router := newTestRouter()
	session := hub.GetOrCreateSession("s1")
	session.Join("alice", "Alice")

	body, _ := json.Marshal(map[string]string{"user_id": "alice", "cursor_pos": "root.children.0"})
	req := httptest.NewRequest(http.MethodPost, "/sessions/s1/presence", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_PresenceUpdate_SessionNotFound(t *testing.T) {
	_, router := newTestRouter()
	body, _ := json.Marshal(map[string]string{"user_id": "alice"})
	req := httptest.NewRequest(http.MethodPost, "/sessions/nonexistent/presence", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandler_GetPresence(t *testing.T) {
	hub, router := newTestRouter()
	session := hub.GetOrCreateSession("s1")
	session.Join("alice", "Alice")

	req := httptest.NewRequest(http.MethodGet, "/sessions/s1/presence", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.NotNil(t, resp["presence"])
}

func TestHandler_GetPresence_SessionNotFound(t *testing.T) {
	_, router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/sessions/nonexistent/presence", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandler_Stream_SSE(t *testing.T) {
	_, router := newTestRouter()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/sessions/s1/stream?user_id=alice&name=Alice", nil)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))
	assert.Contains(t, w.Body.String(), "event: sync")
}

func TestHandler_Stream_MissingUserID(t *testing.T) {
	_, router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/sessions/s1/stream", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandler_ListSessions_AfterJoin(t *testing.T) {
	hub, router := newTestRouter()
	hub.GetOrCreateSession("s1")
	hub.GetOrCreateSession("s2")

	req := httptest.NewRequest(http.MethodGet, "/sessions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, float64(2), resp["count"])
}

func TestHandler_Operation_RemoveNode(t *testing.T) {
	hub, router := newTestRouter()
	session := hub.GetOrCreateSession("s1")
	session.Join("alice", "Alice")

	// First add a node
	child, _ := json.Marshal(map[string]interface{}{
		"slot": "default", "primitive": "button",
	})
	addOp := Operation{ID: "op1", Type: OpAddNode, Value: child, UserID: "alice"}
	require.NoError(t, session.ApplyOperation(addOp))

	// Then add another child
	child2, _ := json.Marshal(map[string]interface{}{
		"slot": "default", "primitive": "card",
	})
	addOp2 := Operation{ID: "op2", Type: OpAddNode, Value: child2, UserID: "alice"}
	require.NoError(t, session.ApplyOperation(addOp2))

	// Now remove via handler
	removeOp := Operation{ID: "op3", Type: OpRemoveNode, Path: "card", UserID: "alice"}
	body, _ := json.Marshal(removeOp)
	req := httptest.NewRequest(http.MethodPost, "/sessions/s1/op", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
