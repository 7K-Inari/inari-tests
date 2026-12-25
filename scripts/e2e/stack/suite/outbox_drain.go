package suite

import (
	"fmt"
	"strconv"
	"strings"
)

// outboxDrainQuery returns delivered|outstanding|dead_letter. The positive
// delivered count prevents an empty or pre-worker result from looking healthy.
const outboxDrainQuery = `SELECT
  (SELECT count(*) FROM outbox_deliveries WHERE status='delivered') || '|' ||
  (SELECT count(*) FROM outbox_deliveries WHERE status IN ('pending','claimed','retry')) || '|' ||
  (SELECT count(*) FROM outbox_deliveries WHERE status='dead_letter')`

func outboxDrainComplete(result string) (bool, error) {
	parts := strings.Split(strings.TrimSpace(result), "|")
	if len(parts) != 3 {
		return false, fmt.Errorf("invalid outbox drain result %q", result)
	}
	counts := make([]int64, 3)
	for i, part := range parts {
		value, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return false, fmt.Errorf("invalid outbox drain result %q: %w", result, err)
		}
		counts[i] = value
	}
	if counts[0] <= 0 {
		return false, nil
	}
	return counts[1] == 0 && counts[2] == 0, nil
}
