package copilot

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandlerChat_Valid(t *testing.T) {
	cp := newTestCopilot()
	router := Handler(cp)

	body := `{"message":"Create a layout with a button"}`
	req := httptest.NewRequest("POST", "/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp CopilotResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.SessionID)
	assert.NotEmpty(t, resp.Message)
}

func TestHandlerChat_EmptyMessage(t *testing.T) {
	cp := newTestCopilot()
	router := Handler(cp)

	body := `{"message":""}`
	req := httptest.NewRequest("POST", "/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Contains(t, resp["error"], "message")
}

func TestHandlerChat_InvalidJSON(t *testing.T) {
	cp := newTestCopilot()
	router := Handler(cp)

	req := httptest.NewRequest("POST", "/chat", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerChat_OversizedBody(t *testing.T) {
	cp := newTestCopilot()
	router := Handler(cp)

	// Body larger than 1MB limit
	largeBody := `{"message":"` + strings.Repeat("x", 1<<21) + `"}`
	req := httptest.NewRequest("POST", "/chat", strings.NewReader(largeBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerSuggest_Valid(t *testing.T) {
	cp := newTestCopilot()
	router := Handler(cp)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "button"},
			},
		},
	}
	body := CopilotRequest{Composition: &tree}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/suggest", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	_, hasSuggestions := resp["suggestions"]
	assert.True(t, hasSuggestions, "response should contain suggestions key")
}

func TestHandlerSuggest_MissingComposition(t *testing.T) {
	cp := newTestCopilot()
	router := Handler(cp)

	body := `{"message":"something"}`
	req := httptest.NewRequest("POST", "/suggest", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Contains(t, resp["error"], "composition")
}

func TestHandlerFix_Valid(t *testing.T) {
	cp := newTestCopilot()
	router := Handler(cp)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "nonexistent"},
			},
		},
	}
	body := CopilotRequest{Composition: &tree}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/fix", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp AutoFixResult
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotNil(t, resp.Original)
}

func TestHandlerFix_MissingComposition(t *testing.T) {
	cp := newTestCopilot()
	router := Handler(cp)

	body := `{"message":"fix it"}`
	req := httptest.NewRequest("POST", "/fix", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Contains(t, resp["error"], "composition")
}
