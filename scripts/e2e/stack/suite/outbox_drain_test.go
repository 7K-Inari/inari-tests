package suite

import (
	"strings"
	"testing"
)

func TestOutboxDrainComplete(t *testing.T) {
	tests := []struct {
		name   string
		result string
		want   bool
	}{
		{name: "delivered with no outstanding or dead letters", result: "14|0|0", want: true},
		{name: "zero delivered is not a healthy empty result", result: "0|0|0", want: false},
		{name: "pending delivery", result: "14|1|0", want: false},
		{name: "dead letter", result: "14|0|1", want: false},
		{name: "whitespace is normalized", result: " 3|0|0\n", want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := outboxDrainComplete(test.result)
			if err != nil {
				t.Fatalf("outboxDrainComplete(%q) unexpected error: %v", test.result, err)
			}
			if got != test.want {
				t.Fatalf("outboxDrainComplete(%q) = %v, want %v", test.result, got, test.want)
			}
		})
	}
}

func TestOutboxDrainCompleteRejectsMalformedResults(t *testing.T) {
	for _, result := range []string{"", "1|0", "1|0|0|0", "x|0|0"} {
		t.Run(result, func(t *testing.T) {
			if _, err := outboxDrainComplete(result); err == nil {
				t.Fatalf("outboxDrainComplete(%q) expected an error", result)
			}
		})
	}
}

func TestOutboxDrainQueryUsesDeliverySchema(t *testing.T) {
	for _, required := range []string{"outbox_deliveries", "status='delivered'", "status='dead_letter'", "'pending','claimed','retry'"} {
		if !strings.Contains(outboxDrainQuery, required) {
			t.Errorf("query does not contain %q", required)
		}
	}
	if strings.Contains(outboxDrainQuery, "published_at") {
		t.Fatal("query still depends on the removed published_at column")
	}
}
