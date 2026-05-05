package snapshot

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupSnapshotHandlerTest() (*Store, http.Handler) {
	store := NewStore(RetentionPolicy{})
	return store, Handler(store)
}

func makeHandlerTree(rootPrimitive string, children ...string) compose.CompositionTree {
	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: rootPrimitive,
			Config:    map[string]interface{}{"columns": 2},
		},
	}
	for _, c := range children {
		tree.Root.Children = append(tree.Root.Children, compose.ChildAssignment{
			Slot:      "default",
			Primitive: c,
		})
	}
	return tree
}

// --- POST /{compID} save snapshot ---

func TestSnapshotHandler_SaveSnapshot(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	tree := makeHandlerTree("grid", "card")
	treeJSON, _ := json.Marshal(tree)
	body, _ := json.Marshal(map[string]interface{}{
		"composition": json.RawMessage(treeJSON),
		"created_by":  "user1",
		"description": "initial",
	})

	req := httptest.NewRequest(http.MethodPost, "/dashboard", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var snap Snapshot
	json.NewDecoder(w.Body).Decode(&snap)
	assert.Equal(t, 1, snap.Version)
	assert.Equal(t, "dashboard", snap.CompositionID)
}

func TestSnapshotHandler_SaveSnapshot_InvalidBody(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodPost, "/dashboard", bytes.NewReader([]byte("bad")))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSnapshotHandler_SaveSnapshot_InvalidComposition(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	body, _ := json.Marshal(map[string]interface{}{
		"composition": "not a valid composition",
	})

	req := httptest.NewRequest(http.MethodPost, "/dashboard", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- GET /{compID} list snapshots ---

func TestSnapshotHandler_ListSnapshots(t *testing.T) {
	store, router := setupSnapshotHandlerTest()
	store.Save("dashboard", makeHandlerTree("grid", "card1"), "user1", "v1")
	store.Save("dashboard", makeHandlerTree("grid", "card1", "card2"), "user1", "v2")

	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, float64(2), resp["total"])
}

// --- GET /{compID}/latest ---

func TestSnapshotHandler_LatestSnapshot(t *testing.T) {
	store, router := setupSnapshotHandlerTest()
	store.Save("dashboard", makeHandlerTree("grid", "card1"), "user1", "v1")
	store.Save("dashboard", makeHandlerTree("grid", "card2"), "user1", "v2")

	req := httptest.NewRequest(http.MethodGet, "/dashboard/latest", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var snap Snapshot
	json.NewDecoder(w.Body).Decode(&snap)
	assert.Equal(t, 2, snap.Version)
}

func TestSnapshotHandler_LatestSnapshot_NotFound(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/nonexistent/latest", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- GET /{compID}/{version} ---

func TestSnapshotHandler_GetSnapshot(t *testing.T) {
	store, router := setupSnapshotHandlerTest()
	store.Save("dashboard", makeHandlerTree("grid"), "user1", "v1")

	req := httptest.NewRequest(http.MethodGet, "/dashboard/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var snap Snapshot
	json.NewDecoder(w.Body).Decode(&snap)
	assert.Equal(t, 1, snap.Version)
}

func TestSnapshotHandler_GetSnapshot_InvalidVersion(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/dashboard/abc", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid version")
}

func TestSnapshotHandler_GetSnapshot_NotFound(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/dashboard/99", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- POST /{compID}/restore/{version} ---

func TestSnapshotHandler_RestoreSnapshot(t *testing.T) {
	store, router := setupSnapshotHandlerTest()
	store.Save("dashboard", makeHandlerTree("grid", "card1"), "user1", "v1")
	store.Save("dashboard", makeHandlerTree("grid", "card2"), "user1", "v2")

	req := httptest.NewRequest(http.MethodPost, "/dashboard/restore/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, float64(1), resp["restored_version"])
}

func TestSnapshotHandler_RestoreSnapshot_InvalidVersion(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodPost, "/dashboard/restore/abc", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSnapshotHandler_RestoreSnapshot_NotFound(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodPost, "/dashboard/restore/99", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- GET /{compID}/diff ---

func TestSnapshotHandler_DiffSnapshots(t *testing.T) {
	store, router := setupSnapshotHandlerTest()
	store.Save("dashboard", makeHandlerTree("grid", "card1"), "user1", "v1")
	store.Save("dashboard", makeHandlerTree("grid", "card1", "card2"), "user1", "v2")

	req := httptest.NewRequest(http.MethodGet, "/dashboard/diff?from=1&to=2", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var diff DiffResult
	json.NewDecoder(w.Body).Decode(&diff)
	assert.Equal(t, 1, diff.FromVersion)
	assert.Equal(t, 2, diff.ToVersion)
}

func TestSnapshotHandler_DiffSnapshots_MissingFrom(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/dashboard/diff?to=2", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "from")
}

func TestSnapshotHandler_DiffSnapshots_MissingTo(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/dashboard/diff?from=1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "to")
}

func TestSnapshotHandler_DiffSnapshots_InvalidFrom(t *testing.T) {
	_, router := setupSnapshotHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/dashboard/diff?from=abc&to=2", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- GET /compositions ---

func TestSnapshotHandler_ListCompositions(t *testing.T) {
	store, router := setupSnapshotHandlerTest()
	store.Save("alpha", makeHandlerTree("grid"), "user1", "")
	store.Save("beta", makeHandlerTree("grid"), "user1", "")

	req := httptest.NewRequest(http.MethodGet, "/compositions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, float64(2), resp["total"])

	_ = require.NoError // prevent unused import
}
