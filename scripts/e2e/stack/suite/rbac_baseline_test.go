package suite

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

type fatalStopRecorder struct {
	message string
}

func (r *fatalStopRecorder) Helper() {}
func (r *fatalStopRecorder) Fatalf(format string, args ...any) {
	r.message = fmt.Sprintf(format, args...)
	panic(r.message)
}

func captureFatal(recorder *fatalStopRecorder, fn func()) (message string) {
	defer func() {
		_ = recover()
		message = recorder.message
	}()
	fn()
	return recorder.message
}

func TestConvergeViewerBaselineRestoresBeforeDependentAssertion(t *testing.T) {
	calls := []string{}
	bindings := map[string]string{"tenant-e2e-org-viewers-editor": "tenant-e2e-org-editor"}
	restore := func() {
		calls = append(calls, "restore")
		delete(bindings, "tenant-e2e-org-viewers-editor")
		bindings["tenant-e2e-org-viewers-viewer"] = "tenant-e2e-org-viewer"
	}
	read := func(name string) (string, error) {
		calls = append(calls, "read:"+name)
		role, ok := bindings[name]
		if !ok {
			return "", errors.New("not found")
		}
		return role, nil
	}
	convergeViewerBaselineWith(t, 100*time.Millisecond, time.Millisecond, restore, read)
	if len(calls) == 0 || calls[0] != "restore" {
		t.Fatalf("first call = %v, want restore before any binding assertion", calls)
	}
	if bindings["tenant-e2e-org-viewers-viewer"] != "tenant-e2e-org-viewer" {
		t.Fatalf("baseline binding = %q, want viewer", bindings["tenant-e2e-org-viewers-viewer"])
	}
	if _, leaked := bindings["tenant-e2e-org-viewers-editor"]; leaked {
		t.Fatal("editor binding leaked after baseline restoration")
	}
}

func TestConvergeViewerBaselineRejectsUnrestoredEditorState(t *testing.T) {
	recorder := &fatalStopRecorder{}
	bindings := map[string]string{"tenant-e2e-org-viewers-editor": "tenant-e2e-org-editor"}
	message := captureFatal(recorder, func() {
		convergeViewerBaselineWith(recorder, 20*time.Millisecond, time.Millisecond,
			func() {},
			func(name string) (string, error) {
				role, ok := bindings[name]
				if !ok {
					return "", errors.New("not found")
				}
				return role, nil
			})
	})
	if !strings.Contains(message, "viewers baseline ClusterRoleBinding present") {
		t.Fatalf("failure = %q, want missing baseline binding error", message)
	}
}

func TestConvergeViewerBaselineRejectsStaleEditorAfterViewerExists(t *testing.T) {
	recorder := &fatalStopRecorder{}
	bindings := map[string]string{
		"tenant-e2e-org-viewers-viewer": "tenant-e2e-org-viewer",
		"tenant-e2e-org-viewers-editor": "tenant-e2e-org-editor",
	}
	message := captureFatal(recorder, func() {
		convergeViewerBaselineWith(recorder, 20*time.Millisecond, time.Millisecond,
			func() {},
			func(name string) (string, error) {
				role, ok := bindings[name]
				if !ok {
					return "", errors.New("not found")
				}
				return role, nil
			})
	})
	if !strings.Contains(message, "stale editor ClusterRoleBinding pruned") {
		t.Fatalf("failure = %q, want stale editor binding error", message)
	}
}
