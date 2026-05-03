package snapshot

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/primitivelayers/primitivelayers/internal/compose"
)

// Handler creates the HTTP handler for snapshot management.
func Handler(store *Store) chi.Router {
	r := chi.NewRouter()
	h := &snapshotHandler{store: store}

	r.Get("/compositions", h.listCompositions)
	r.Post("/{compID}", h.saveSnapshot)
	r.Get("/{compID}", h.listSnapshots)
	r.Get("/{compID}/latest", h.latestSnapshot)
	r.Get("/{compID}/{version}", h.getSnapshot)
	r.Post("/{compID}/restore/{version}", h.restoreSnapshot)
	r.Get("/{compID}/diff", h.diffSnapshots)

	return r
}

type snapshotHandler struct {
	store *Store
}

func (h *snapshotHandler) listCompositions(w http.ResponseWriter, r *http.Request) {
	ids := h.store.ListCompositions()
	writeJSONSnap(w, http.StatusOK, map[string]interface{}{
		"compositions": ids,
		"total":        len(ids),
	})
}

func (h *snapshotHandler) saveSnapshot(w http.ResponseWriter, r *http.Request) {
	compID := chi.URLParam(r, "compID")
	var req struct {
		Composition json.RawMessage `json:"composition"`
		CreatedBy   string          `json:"created_by"`
		Description string          `json:"description"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSONSnap(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	var tree compositionTreeWrapper
	if err := json.Unmarshal(req.Composition, &tree); err != nil {
		writeJSONSnap(w, http.StatusBadRequest, map[string]string{"error": "invalid composition"})
		return
	}

	snap, err := h.store.Save(compID, tree.CompositionTree, req.CreatedBy, req.Description)
	if err != nil {
		writeJSONSnap(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSONSnap(w, http.StatusCreated, snap)
}

func (h *snapshotHandler) listSnapshots(w http.ResponseWriter, r *http.Request) {
	compID := chi.URLParam(r, "compID")
	snaps := h.store.List(compID)
	writeJSONSnap(w, http.StatusOK, map[string]interface{}{
		"snapshots": snaps,
		"total":     len(snaps),
	})
}

func (h *snapshotHandler) latestSnapshot(w http.ResponseWriter, r *http.Request) {
	compID := chi.URLParam(r, "compID")
	snap, err := h.store.Latest(compID)
	if err != nil {
		writeJSONSnap(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSONSnap(w, http.StatusOK, snap)
}

func (h *snapshotHandler) getSnapshot(w http.ResponseWriter, r *http.Request) {
	compID := chi.URLParam(r, "compID")
	versionStr := chi.URLParam(r, "version")
	version, err := strconv.Atoi(versionStr)
	if err != nil {
		writeJSONSnap(w, http.StatusBadRequest, map[string]string{"error": "invalid version"})
		return
	}

	snap, err := h.store.Get(compID, version)
	if err != nil {
		writeJSONSnap(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSONSnap(w, http.StatusOK, snap)
}

func (h *snapshotHandler) restoreSnapshot(w http.ResponseWriter, r *http.Request) {
	compID := chi.URLParam(r, "compID")
	versionStr := chi.URLParam(r, "version")
	version, err := strconv.Atoi(versionStr)
	if err != nil {
		writeJSONSnap(w, http.StatusBadRequest, map[string]string{"error": "invalid version"})
		return
	}

	tree, err := h.store.Restore(compID, version)
	if err != nil {
		writeJSONSnap(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	writeJSONSnap(w, http.StatusOK, map[string]interface{}{
		"restored_version": version,
		"composition":      tree,
	})
}

func (h *snapshotHandler) diffSnapshots(w http.ResponseWriter, r *http.Request) {
	compID := chi.URLParam(r, "compID")

	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	from, err := strconv.Atoi(fromStr)
	if err != nil {
		writeJSONSnap(w, http.StatusBadRequest, map[string]string{"error": "invalid 'from' version"})
		return
	}
	to, err := strconv.Atoi(toStr)
	if err != nil {
		writeJSONSnap(w, http.StatusBadRequest, map[string]string{"error": "invalid 'to' version"})
		return
	}

	diff, err := h.store.Diff(compID, from, to)
	if err != nil {
		writeJSONSnap(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	writeJSONSnap(w, http.StatusOK, diff)
}

// compositionTreeWrapper allows unmarshaling from raw JSON
type compositionTreeWrapper struct {
	compose.CompositionTree
}

func writeJSONSnap(w http.ResponseWriter, status int, v interface{}) {
	buf, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(buf)
}
