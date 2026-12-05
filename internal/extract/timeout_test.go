
package extract

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAmazonTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")

			select {
			case <-time.After(7 * time.Second):
				_, _ = w.Write([]byte(
					"<html><body>This response arrived too late for AgentEye.</body></html>",
				))
			case <-r.Context().Done():
				return
			}
		},
	))
	defer server.Close()

	engine := New(5*time.Second, 1024*1024)

	// Test-only transport: permits the local httptest server.
	// Production continues to use safeTransport().
	engine.transport = http.DefaultTransport

	start := time.Now()

	_, err := engine.Extract(context.Background(), server.URL)

	elapsedMS := time.Since(start).Milliseconds()

	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("expected ErrTimeout, got: %v", err)
	}

	if elapsedMS >= 6000 {
		t.Fatalf(
			"timeout took too long: %d ms (expected less than 6000 ms)",
			elapsedMS,
		)
	}

	t.Logf("Amazon timeout test passed in %d ms", elapsedMS)
}
