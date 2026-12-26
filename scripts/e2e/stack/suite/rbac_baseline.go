package suite

import (
	"strings"
	"time"

	"7k-inari/inari-tests/scripts/e2e/stack/internal/poll"
)

func convergeViewerBaselineWith(t poll.T, timeout, interval time.Duration, restore func(), readBinding func(string) (string, error)) {
	t.Helper()
	restore()
	poll.Eventually(t, timeout, interval, func() (bool, error) {
		role, err := readBinding("tenant-e2e-org-viewers-viewer")
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return false, nil
			}
			return false, err
		}
		return role == "tenant-e2e-org-viewer", nil
	}, "viewers baseline ClusterRoleBinding present")
	poll.Eventually(t, timeout, interval, func() (bool, error) {
		_, err := readBinding("tenant-e2e-org-viewers-editor")
		if err == nil {
			return false, nil
		}
		if strings.Contains(err.Error(), "not found") {
			return true, nil
		}
		return false, err
	}, "stale editor ClusterRoleBinding pruned")
}
