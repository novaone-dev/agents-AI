package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"agenteye/internal/extract"
)

type server struct {
	apiKey string
	engine *extract.Engine
}

type request struct {
	URL string `json:"url"`
}

type response struct {
	Success bool             `json:"success"`
	Charged bool             `json:"charged"`
	Reason  string           `json:"reason"`
	URL     string           `json:"url,omitempty"`
	Data    *extract.Content `json:"data,omitempty"`
	Elapsed int64            `json:"elapsed_ms"`
	Request string           `json:"request_id,omitempty"`
}

func main() {
	key := strings.TrimSpace(os.Getenv("AGENTEYE_API_KEY"))
	if key == "" {
		log.Fatal("AGENTEYE_API_KEY is required; refusing to start with a public default key")
	}
	timeout := envInt("HTTP_TIMEOUT_SECONDS", 3 )

if timeout > 5 {
	timeout = 5
}

maxBody := int64(envInt("MAX_BODY_BYTES", 5*1024*1024))

engine := extract.New(
	time.Duration(timeout)*time.Second,
	maxBody,
)
	s := &server{apiKey: key, engine: engine}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "AgentEye"})
	})
	mux.HandleFunc("POST /v1/extract", s.extract)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	httpServer := &http.Server{
		Addr: ":" + port, Handler: mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("AgentEye listening on :%s", port)
	log.Fatal(httpServer.ListenAndServe())
}

func (s *server) extract(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	if r.Header.Get("X-API-Key") != s.apiKey {
		writeJSON(w, http.StatusUnauthorized, response{Success: false, Charged: false, Reason: "invalid_api_key"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()

	var in request
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, response{Success: false, Charged: false, Reason: "invalid_json"})
		return
	}
	if strings.TrimSpace(in.URL) == "" {
		writeJSON(w, http.StatusBadRequest, response{Success: false, Charged: false, Reason: "url_required"})
		return
	}

	result, err := s.engine.Extract(r.Context(), in.URL)
	out := response{Success: err == nil, Charged: false, URL: in.URL, Elapsed: time.Since(start).Milliseconds()}
	if err != nil {
		out.Reason = reason(err)
	} else {
		out.Data = result
		// "charged" means billable success, not that a payment was collected.
		// Connect a billing provider before representing this as a real payment.
		out.Charged = true
	}
	writeJSON(w, http.StatusOK, out)
}

func reason(err error) string {
	switch {
	case errors.Is(err, extract.ErrInvalidURL):
		return "invalid_url"
	case errors.Is(err, extract.ErrBlockedAddress):
		return "ssrf_blocked"
	case errors.Is(err, extract.ErrTimeout):
		return "timeout"
	case errors.Is(err, extract.ErrHTTPStatus):
		return "http_error"
	case errors.Is(err, extract.ErrUnsupportedType):
		return "unsupported_content_type"
	case errors.Is(err, extract.ErrTooLarge):
		return "page_too_large"
	case errors.Is(err, extract.ErrJSRequired):
		return "js_required"
	case errors.Is(err, extract.ErrLowQuality):
		return "insufficient_content"
	case errors.Is(err, extract.ErrNavigationOnly):
		return "navigation_only"
	default:
		return "extraction_failed"
	}
}

func envInt(name string, fallback int) int {
	v, err := strconv.Atoi(os.Getenv(name))
	if err != nil || v < 1 {
		return fallback
	}
	return v
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
