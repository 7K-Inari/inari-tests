//go:build e2e

package suite

import (
	"time"

	"7k-inari/inari-tests/scripts/e2e/stack/internal/kube"
)

// ConvergeRBACBaseline restores the shared viewers→viewer mapping, then waits
// for the actual Kubernetes baseline: the viewer binding exists and the editor
// binding is gone. It runs before the baseline spec and AfterAll, so a stale
// flip cannot leak into this run or the next one without failing loudly.
func ConvergeRBACBaseline(t TB, e *Env) {
	t.Helper()
	convergeViewerBaselineWith(t, 60*time.Second, time.Second,
		func() {
			FlipRBACMapping(t, e, "viewers", "viewer")
			SyncRBAC(t, e)
		},
		func(name string) (string, error) {
			return kube.Kubectl("get", "clusterrolebinding", name, "-o", "jsonpath={.roleRef.name}")
		})
}
