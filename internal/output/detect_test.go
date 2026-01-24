package output

import (
	"testing"
)

func TestIsInteractive(t *testing.T) {
	// When running under `go test`, stdin/stdout are typically not TTYs,
	// so IsInteractive() should return false.
	if IsInteractive() {
		t.Skip("Test is running in a TTY environment, skipping")
	}
	// In non-TTY test environment, this should be false
	if got := IsInteractive(); got != false {
		t.Errorf("IsInteractive() = %v, want false (not a TTY)", got)
	}
}
