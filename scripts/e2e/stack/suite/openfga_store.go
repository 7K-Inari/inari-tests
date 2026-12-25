package suite

import (
	"time"

	"7k-inari/inari-tests/scripts/e2e/stack/internal/poll"
)

// resolveOpenFGAStoreID applies the suite's bounded-poll contract to store
// resolution itself. DNS/service warmup errors and empty responses are not
// permanent failures; a non-empty store ID is required before any Check call.
func resolveOpenFGAStoreID(t poll.T, timeout, interval time.Duration, resolve func() (string, error)) string {
	t.Helper()
	var storeID string
	poll.Eventually(t, timeout, interval, func() (bool, error) {
		candidate, err := resolve()
		if err != nil {
			return false, nil
		}
		if candidate == "" {
			return false, nil
		}
		storeID = candidate
		return true, nil
	}, "OpenFGA store resolution")
	return storeID
}
