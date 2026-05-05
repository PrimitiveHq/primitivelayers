package advisor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandler_AdviseValid(t *testing.T) {
	llm := &mockLLM{
		responses: []string{
			"```json\n{\"root\":{\"primitive\":\"layout-grid\",\"children\":[]}}\n```\nA simple grid.",
		},
	}
	advisor := setupTestAdvisor(llm)
	router := Handler(advisor)

	body := `{"intent":"create a dashboard layout"}`
	req := httptest.NewRequest("POST", "/advise", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp AdvisResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp.Valid)
	assert.NotNil(t, resp.Composition)
}

func TestHandler_AdviseMissingIntent(t *testing.T) {
	advisor := setupTestAdvisor(&mockLLM{})
	router := Handler(advisor)

	body := `{"preferences":{"style":"modern"}}`
	req := httptest.NewRequest("POST", "/advise", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Contains(t, resp["error"], "intent")
}

func TestHandler_AdviseInvalidJSON(t *testing.T) {
	advisor := setupTestAdvisor(&mockLLM{})
	router := Handler(advisor)

	req := httptest.NewRequest("POST", "/advise", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNewHTTPLLMClient(t *testing.T) {
	client := NewHTTPLLMClient("https://api.example.com/v1/chat", "test-key", "gpt-4")

	assert.Equal(t, "https://api.example.com/v1/chat", client.apiURL)
	assert.Equal(t, "test-key", client.apiKey)
	assert.Equal(t, "gpt-4", client.model)
	assert.NotNil(t, client.client)
	assert.Equal(t, 60*1_000_000_000, int(client.client.Timeout)) // 60s in nanoseconds
}

func TestHTTPLLMClient_Complete_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		resp := map[string]interface{}{
			"choices": []map[string]interface{}{
				{"message": map[string]string{"content": "Hello from LLM"}},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewHTTPLLMClient(server.URL, "test-key", "test-model")
	result, err := client.Complete(context.Background(), "test prompt")

	require.NoError(t, err)
	assert.Equal(t, "Hello from LLM", result)
}

func TestHTTPLLMClient_Complete_Non200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, "rate limited")
	}))
	defer server.Close()

	client := NewHTTPLLMClient(server.URL, "key", "model")
	_, err := client.Complete(context.Background(), "test")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "429")
}

func TestHTTPLLMClient_Complete_EmptyChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{"choices": []interface{}{}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewHTTPLLMClient(server.URL, "key", "model")
	_, err := client.Complete(context.Background(), "test")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no choices")
}

func TestHTTPLLMClient_Complete_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Delay to allow cancellation
		<-r.Context().Done()
	}))
	defer server.Close()

	client := NewHTTPLLMClient(server.URL, "key", "model")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := client.Complete(ctx, "test")
	require.Error(t, err)
}
