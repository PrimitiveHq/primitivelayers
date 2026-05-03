package registry

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Handler creates the HTTP handler for the registry API.
func Handler(store *Store) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	h := &handler{store: store}

	// Organization endpoints
	r.Post("/orgs", h.createOrg)
	r.Get("/orgs/{orgID}", h.getOrg)
	r.Get("/orgs/{orgID}/primitives", h.listOrgPrimitives)

	// Publishing (requires API key)
	r.With(h.requireAuth).Post("/publish", h.publish)

	// Public discovery
	r.Post("/search", h.search)
	r.Get("/primitives/{orgID}/{primitiveID}", h.getPrimitive)

	// Health
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return r
}

type handler struct {
	store *Store
}

func (h *handler) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing authorization"})
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		orgID, err := h.store.AuthenticateKey(token)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid API key"})
			return
		}
		r.Header.Set("X-Org-ID", orgID)
		next.ServeHTTP(w, r)
	})
}

func (h *handler) createOrg(w http.ResponseWriter, r *http.Request) {
	var org Organization
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&org); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if org.ID == "" || org.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id and name are required"})
		return
	}
	if err := h.store.CreateOrg(&org); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, org)
}

func (h *handler) getOrg(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	org, err := h.store.GetOrg(orgID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, org)
}

func (h *handler) listOrgPrimitives(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	prims := h.store.ListByOrg(orgID)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"org_id":     orgID,
		"primitives": prims,
		"total":      len(prims),
	})
}

func (h *handler) publish(w http.ResponseWriter, r *http.Request) {
	orgID := r.Header.Get("X-Org-ID")
	var req PublishRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.OrgID == "" {
		req.OrgID = orgID
	}
	if req.OrgID != orgID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "cannot publish to another organization"})
		return
	}

	resp, err := h.store.Publish(req.OrgID, req.Primitives)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *handler) search(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	resp := h.store.Search(req)
	writeJSON(w, http.StatusOK, resp)
}

func (h *handler) getPrimitive(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	primID := chi.URLParam(r, "primitiveID")

	pub, err := h.store.Get(orgID, primID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, pub)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	buf, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(buf)
}
