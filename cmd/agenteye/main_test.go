
package main

import (
	"testing"

	"agenteye/internal/extract"
)

func TestTimeoutReason(t *testing.T) {
	got := reason(extract.ErrTimeout)

	if got != "timeout" {
		t.Fatalf("expected reason timeout, got %q", got)
	}
}
