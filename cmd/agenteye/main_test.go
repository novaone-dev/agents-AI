package main

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"agenteye/internal/extract"
)

func testServer() *server {
	return &server{
		apiKeyHashes: [][32]byte{sha256.Sum256([]byte("test-agenteye-api-key"))},
		engine:       extract.New(3*time.Second, 5*1024*1024),
		slots:        make(chan struct{}, 1),
	}
}

func TestTimeoutReason(t *testing.T) {
	if got := reason(extract.ErrTimeout); got != "timeout" {
		t.Fatalf("expected reason timeout, got %q", got)
	}
	if got := statusForReason("timeout"); got != http.StatusGatewayTimeout {
		t.Fatalf("expected HTTP 504 for timeout, got %d", got)
	}
}

func TestPublicPages(t *testing.T) {
	handler := routes(testServer())
	for _, path := range []string{"/", "/docs"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, path, nil)
		handler.ServeHTTP(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d", path, recorder.Code)
		}
		if !strings.Contains(recorder.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("GET %s: expected HTML content type", path)
		}
	}
}

func TestOpenAPIDocumentIsValidJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	routes(testServer()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	var document map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &document); err != nil {
		t.Fatalf("OpenAPI endpoint did not return valid JSON: %v", err)
	}
	if document["openapi"] != "3.1.0" {
		t.Fatalf("unexpected OpenAPI version: %v", document["openapi"])
	}
}

func TestExtractRequiresAPIKey(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/extract",
		strings.NewReader(`{"url":"https://example.com"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	routes(testServer()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), `"reason":"invalid_api_key"`) {
		t.Fatalf("expected invalid_api_key response, got %s", recorder.Body.String())
	}
}

func TestExtractRejectsWrongContentType(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/extract",
		strings.NewReader(`{"url":"https://example.com"}`),
	)
	request.Header.Set("X-API-Key", "test-agenteye-api-key")
	request.Header.Set("Content-Type", "text/plain")
	routes(testServer()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415, got %d", recorder.Code)
	}
}

func TestExtractRejectsInvalidURLWith400(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/extract",
		strings.NewReader(`{"url":"ftp://example.com/file"}`),
	)
	request.Header.Set("X-API-Key", "test-agenteye-api-key")
	request.Header.Set("Content-Type", "application/json")
	routes(testServer()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"reason":"invalid_url"`) {
		t.Fatalf("expected invalid_url, got %s", recorder.Body.String())
	}
}

func TestExtractRejectsSaturatedInstance(t *testing.T) {
	s := testServer()
	s.slots <- struct{}{}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/extract",
		strings.NewReader(`{"url":"https://example.com"}`),
	)
	request.Header.Set("X-API-Key", "test-agenteye-api-key")
	request.Header.Set("Content-Type", "application/json")
	routes(s).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), `"reason":"service_busy"`) {
		t.Fatalf("expected service_busy, got %s", recorder.Body.String())
	}
}

func TestExtractRejectsTrailingJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/extract",
		strings.NewReader(`{"url":"ftp://example.com"} {"extra":true}`),
	)
	request.Header.Set("X-API-Key", "test-agenteye-api-key")
	request.Header.Set("Content-Type", "application/json")
	routes(testServer()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest ||
		!strings.Contains(recorder.Body.String(), `"reason":"invalid_json"`) {
		t.Fatalf(
			"expected invalid_json 400, got %d: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}
}