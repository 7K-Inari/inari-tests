package suite

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

type fatalRecorder struct {
	message string
}

func (r *fatalRecorder) Helper() {}
func (r *fatalRecorder) Fatalf(format string, args ...any) {
	r.message = fmt.Sprintf(format, args...)
}

func TestResolveOpenFGAStoreIDRetriesTransientErrors(t *testing.T) {
	calls := 0
	storeID := resolveOpenFGAStoreID(t, 100*time.Millisecond, time.Millisecond, func() (string, error) {
		calls++
		if calls < 3 {
			return "", errors.New("temporary DNS failure")
		}
		return "store-1", nil
	})
	if storeID != "store-1" {
		t.Fatalf("storeID = %q, want store-1", storeID)
	}
	if calls != 3 {
		t.Fatalf("resolver calls = %d, want 3", calls)
	}
}

func TestResolveOpenFGAStoreIDFailsClosedOnPersistentError(t *testing.T) {
	recorder := &fatalRecorder{}
	calls := 0
	resolveOpenFGAStoreID(recorder, 20*time.Millisecond, time.Millisecond, func() (string, error) {
		calls++
		return "", errors.New("temporary DNS failure")
	})
	if calls == 0 {
		t.Fatal("resolver was never called")
	}
	if !strings.Contains(recorder.message, "OpenFGA store resolution") {
		t.Fatalf("failure = %q, want bounded store-resolution timeout", recorder.message)
	}
}

func TestResolveOpenFGAStoreIDRejectsEmptyResponse(t *testing.T) {
	recorder := &fatalRecorder{}
	resolveOpenFGAStoreID(recorder, 20*time.Millisecond, time.Millisecond, func() (string, error) {
		return "", nil
	})
	if !strings.Contains(recorder.message, "OpenFGA store resolution") {
		t.Fatalf("failure = %q, want empty store-resolution timeout", recorder.message)
	}
}
