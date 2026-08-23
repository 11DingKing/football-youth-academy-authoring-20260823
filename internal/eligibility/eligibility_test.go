package eligibility

import (
	"testing"
	"time"
)

func TestEligibilityPolicies(t *testing.T) {
	now := time.Now().UTC()
	for _, code := range []string{"academy", "school", "match"} {
		p := NewAgeBand(code, 10, now.Add(-time.Second))
		if err := p.Validate(now); err != nil {
			t.Fatal(err)
		}
		if !p.Allows(5) {
			t.Fatalf("%s rejected", code)
		}
		if p.Describe() == "" {
			t.Fatal("empty description")
		}
	}
}
