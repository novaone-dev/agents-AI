package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"agenteye/internal/extract"
)

const (
	maxRequestBytes = 16 * 1024
	defaultMaxBody  = 5 * 1024 * 1024
	maxAllowedBody  = 10 * 1024 * 1024
)

type server struct {
	apiKeyHashes [][32]byte
	engine       *extract.Engine
	slots        chan struct{}
}

type request struct {
	URL string `json:"url"`
}

type response struct {
	Success       bool             `json:"success"`
	Billable      bool             `json:"billable"`
	Charged       bool             `json:"charged"`
	BillingStatus string           `json:"billing_status"`
	Reason        string           `json:"reason"`
	URL           string           `json:"url,omitempty"`
	Data          *extract.Content `json:"data,omitempty"`
	Elapsed       int64            `json:"elapsed_ms"`
	RequestID     string           `json:"request_id"`
}

func main() {
	keyHashes, err := configuredAPIKeys()
	if err != nil {
		log.Fatal(err)
	}

	timeoutSeconds := envInt("HTTP_TIMEOUT_SECONDS", 3)
	if timeoutSeconds > 5 {
		timeoutSeconds = 5
	}

	maxBody := envInt("MAX_BODY_BYTES", defaultMaxBody)
	if maxBody < 64*1024 {
		maxBody = defaultMaxBody
	}
	if maxBody > maxAllowedBody {
		maxBody = maxAllowedBody
	}

	maxConcurrent := envInt("MAX_CONCURRENT_EXTRACTIONS", 8)
	if maxConcurrent > 64 {
		maxConcurrent = 64
	}

	engine := extract.New(time.Duration(timeoutSeconds)*time.Second, int64(maxBody))
	s := &server{
		apiKeyHashes: keyHashes,
		engine:       engine,
		slots:        make(chan struct{}, maxConcurrent),
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		log.Fatalf("invalid PORT %q: expected a number from 1 to 65535", port)
	}

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           routes(s),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-shutdownContext.Done()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}()

	log.Printf("AgentEye listening on :%s", port)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func routes(s *server) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.landing)
	mux.HandleFunc("GET /docs", s.docs)
	mux.HandleFunc("GET /openapi.json", s.openAPI)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"service": "AgentEye",
			"status":  "ok",
		})
	})

	mux.HandleFunc("POST /v1/extract", s.extract)
	mux.HandleFunc("/", s.notFound)

	return accessLog(securityHeaders(mux))
}

func (s *server) extract(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	requestID := newRequestID()
	w.Header().Set("X-Request-ID", requestID)

	if !s.authorized(r.Header.Get("X-API-Key")) {
		writeFailure(
			w,
			http.StatusUnauthorized,
			"invalid_api_key",
			requestID,
			time.Since(started),
			"",
		)
		return
	}

	mediaType, _, mediaErr := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaErr != nil || mediaType != "application/json" {
		writeFailure(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			requestID,
			time.Since(started),
			"",
		)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	defer r.Body.Close()

	var in request
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&in); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeFailure(
				w,
				http.StatusRequestEntityTooLarge,
				"request_too_large",
				requestID,
				time.Since(started),
				"",
			)
			return
		}

		writeFailure(
			w,
			http.StatusBadRequest,
			"invalid_json",
			requestID,
			time.Since(started),
			"",
		)
		return
	}

	// Reject a second JSON value or trailing garbage instead of silently ignoring it.
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeFailure(
			w,
			http.StatusBadRequest,
			"invalid_json",
			requestID,
			time.Since(started),
			"",
		)
		return
	}

	in.URL = strings.TrimSpace(in.URL)
	if in.URL == "" {
		writeFailure(
			w,
			http.StatusBadRequest,
			"url_required",
			requestID,
			time.Since(started),
			"",
		)
		return
	}

	if s.engine == nil {
		writeFailure(
			w,
			http.StatusServiceUnavailable,
			"service_unavailable",
			requestID,
			time.Since(started),
			"",
		)
		return
	}

	// A bounded in-flight queue protects a small instance from concurrent bursts.
	// This is not a per-customer quota or a requests-per-minute rate limit.
	if s.slots != nil {
		select {
		case s.slots <- struct{}{}:
			defer func() {
				<-s.slots
			}()
		default:
			w.Header().Set("Retry-After", "2")
			writeFailure(
				w,
				http.StatusServiceUnavailable,
				"service_busy",
				requestID,
				time.Since(started),
				in.URL,
			)
			return
		}
	}

	result, err := s.engine.Extract(r.Context(), in.URL)
	elapsed := time.Since(started)

	if err != nil {
		reasonCode := reason(err)
		writeFailure(
			w,
			statusForReason(reasonCode),
			reasonCode,
			requestID,
			elapsed,
			in.URL,
		)
		return
	}

	out := response{
		Success:       true,
		Billable:      true,
		Charged:       false,
		BillingStatus: "not_configured",
		Reason:        "",
		URL:           in.URL,
		Data:          result,
		Elapsed:       elapsed.Milliseconds(),
		RequestID:     requestID,
	}

	writeJSON(w, http.StatusOK, out)
}

func (s *server) authorized(candidate string) bool {
	if candidate == "" {
		return false
	}

	candidateHash := sha256.Sum256([]byte(candidate))
	matched := 0

	for _, allowedHash := range s.apiKeyHashes {
		matched |= subtle.ConstantTimeCompare(candidateHash[:], allowedHash[:])
	}

	return matched == 1
}

func configuredAPIKeys() ([][32]byte, error) {
	raw := strings.TrimSpace(os.Getenv("AGENTEYE_API_KEYS"))
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("AGENTEYE_API_KEY"))
	}

	if raw == "" {
		return nil, errors.New(
			"AGENTEYE_API_KEY or AGENTEYE_API_KEYS is required; refusing to start without authentication",
		)
	}

	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	})

	keys := make([][32]byte, 0, len(parts))
	seen := make(map[[32]byte]struct{})

	for _, part := range parts {
		key := strings.TrimSpace(part)
		if key == "" {
			continue
		}

		hash := sha256.Sum256([]byte(key))
		if _, exists := seen[hash]; exists {
			continue
		}

		seen[hash] = struct{}{}
		keys = append(keys, hash)
	}

	if len(keys) == 0 {
		return nil, errors.New(
			"no valid API keys found in AGENTEYE_API_KEYS or AGENTEYE_API_KEY",
		)
	}

	return keys, nil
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

func statusForReason(code string) int {
	switch code {
	case "invalid_url", "invalid_json", "url_required":
		return http.StatusBadRequest
	case "ssrf_blocked":
		return http.StatusForbidden
	case "timeout":
		return http.StatusGatewayTimeout
	case "unsupported_content_type", "unsupported_media_type":
		return http.StatusUnsupportedMediaType
	case "page_too_large", "request_too_large":
		return http.StatusRequestEntityTooLarge
	case "js_required", "insufficient_content", "navigation_only":
		return http.StatusUnprocessableEntity
	case "service_busy", "service_unavailable":
		return http.StatusServiceUnavailable
	case "http_error", "extraction_failed":
		return http.StatusBadGateway
	default:
		return http.StatusBadGateway
	}
}

func writeFailure(
	w http.ResponseWriter,
	status int,
	code string,
	requestID string,
	elapsed time.Duration,
	targetURL string,
) {
	writeJSON(w, status, response{
		Success:       false,
		Billable:      false,
		Charged:       false,
		BillingStatus: "not_configured",
		Reason:        code,
		URL:           targetURL,
		Elapsed:       elapsed.Milliseconds(),
		RequestID:     requestID,
	})
}

func newRequestID() string {
	var id [12]byte

	if _, err := rand.Read(id[:]); err == nil {
		return hex.EncodeToString(id[:])
	}

	return fmt.Sprintf("req-%d", time.Now().UnixNano())
}

func envInt(name string, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name)))
	if err != nil || value < 1 {
		return fallback
	}

	return value
}

type statusCapture struct {
	http.ResponseWriter
	status int
}

func (w *statusCapture) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}

	w.ResponseWriter.WriteHeader(status)
}

func (w *statusCapture) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}

	return w.ResponseWriter.Write(data)
}

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		captured := &statusCapture{ResponseWriter: w}

		next.ServeHTTP(captured, r)

		requestID := captured.Header().Get("X-Request-ID")
		if requestID != "" {
			status := captured.status
			if status == 0 {
				status = http.StatusOK
			}

			// Deliberately omit the target URL and API key from application logs.
			log.Printf(
				"api request_id=%s method=%s path=%s status=%d elapsed_ms=%d",
				requestID,
				r.Method,
				r.URL.Path,
				status,
				time.Since(started).Milliseconds(),
			)
		}
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set(
			"Content-Security-Policy",
			"default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'none'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'",
		)

		next.ServeHTTP(w, r)
	})
}

func (s *server) notFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/v1/") || strings.HasSuffix(r.URL.Path, ".json") {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"reason":  "not_found",
			"message": "Endpoint not found. See /docs.",
		})
		return
	}

	http.Error(w, "Page not found. Visit /docs for the API reference.", http.StatusNotFound)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}