package registry

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupHandlerTest() (*Store, http.Handler) {
	store := NewStore()
	return store, Handler(store)
}

// --- requireAuth middleware tests ---

func TestHandler_RequireAuth_MissingToken(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	req := httptest.NewRequest(http.MethodPost, "/publish", bytes.NewReader([]byte(`{}`)))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "missing authorization")
}

func TestHandler_RequireAuth_InvalidToken(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	req := httptest.NewRequest(http.MethodPost, "/publish", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid API key")
}

func TestHandler_RequireAuth_ValidToken(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.SetAPIKey("valid-key", "acme")

	body, _ := json.Marshal(PublishRequest{
		OrgID:      "acme",
		Primitives: []*primitives.Primitive{},
	})
	req := httptest.NewRequest(http.MethodPost, "/publish", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer valid-key")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// --- POST /orgs tests ---

func TestHandler_CreateOrg(t *testing.T) {
	_, router := setupHandlerTest()

	body, _ := json.Marshal(Organization{ID: "acme", Name: "Acme Corp"})
	req := httptest.NewRequest(http.MethodPost, "/orgs", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp Organization
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, "acme", resp.ID)
}

func TestHandler_CreateOrg_Duplicate(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	body, _ := json.Marshal(Organization{ID: "acme", Name: "Acme2"})
	req := httptest.NewRequest(http.MethodPost, "/orgs", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestHandler_CreateOrg_MissingFields(t *testing.T) {
	_, router := setupHandlerTest()

	body, _ := json.Marshal(Organization{ID: "", Name: ""})
	req := httptest.NewRequest(http.MethodPost, "/orgs", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandler_CreateOrg_InvalidJSON(t *testing.T) {
	_, router := setupHandlerTest()

	req := httptest.NewRequest(http.MethodPost, "/orgs", bytes.NewReader([]byte("bad")))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- GET /orgs/{orgID} tests ---

func TestHandler_GetOrg(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	req := httptest.NewRequest(http.MethodGet, "/orgs/acme", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp Organization
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, "Acme", resp.Name)
}

func TestHandler_GetOrg_NotFound(t *testing.T) {
	_, router := setupHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/orgs/nonexistent", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- POST /publish tests ---

func TestHandler_Publish_Valid(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.SetAPIKey("key-1", "acme")

	body, _ := json.Marshal(PublishRequest{
		OrgID: "acme",
		Primitives: []*primitives.Primitive{
			{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/publish", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer key-1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp PublishResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, 1, resp.Published)
}

func TestHandler_Publish_WrongOrg(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.CreateOrg(&Organization{ID: "other", Name: "Other"})
	store.SetAPIKey("key-1", "acme")

	body, _ := json.Marshal(PublishRequest{
		OrgID:      "other",
		Primitives: []*primitives.Primitive{},
	})
	req := httptest.NewRequest(http.MethodPost, "/publish", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer key-1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "cannot publish to another organization")
}

// --- GET /primitives/{orgID}/{primitiveID} tests ---

func TestHandler_GetPrimitive(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.Publish("acme", []*primitives.Primitive{
		{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}},
	})

	req := httptest.NewRequest(http.MethodGet, "/primitives/acme/btn", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_GetPrimitive_NotFound(t *testing.T) {
	_, router := setupHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/primitives/acme/nonexistent", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- POST /search tests ---

func TestHandler_Search(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.Publish("acme", []*primitives.Primitive{
		{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction", Description: "A button"}},
	})

	body, _ := json.Marshal(SearchRequest{Query: "btn"})
	req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp SearchResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, 1, resp.Total)
}

func TestHandler_Search_InvalidJSON(t *testing.T) {
	_, router := setupHandlerTest()
	req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewReader([]byte("bad")))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- GET /orgs/{orgID}/primitives tests ---

func TestHandler_ListOrgPrimitives(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.Publish("acme", []*primitives.Primitive{
		{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}},
	})

	req := httptest.NewRequest(http.MethodGet, "/orgs/acme/primitives", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, float64(1), resp["total"])
}

// --- GET /health tests ---

func TestHandler_Health(t *testing.T) {
	_, router := setupHandlerTest()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}

// --- Helpers ---

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	writeJSON(w, http.StatusOK, map[string]string{"key": "value"})

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
	assert.Contains(t, w.Body.String(), "value")
}

func TestHandler_Publish_InvalidBody(t *testing.T) {
	store, router := setupHandlerTest()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.SetAPIKey("key-1", "acme")

	req := httptest.NewRequest(http.MethodPost, "/publish", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Authorization", "Bearer key-1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	_ = require.NoError // prevent unused import
}
