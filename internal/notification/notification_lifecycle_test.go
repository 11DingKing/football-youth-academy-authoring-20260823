package notification

import (
	"testing"
	"time"
)

func TestChannelPreferenceLifecycle1(t *testing.T) {
	now := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		limit, value    int
		active, allowed bool
	}{
		{"within limit", 10, 4, true, true},
		{"at limit", 10, 10, true, true},
		{"above limit", 10, 11, true, false},
		{"unlimited", 0, 200, true, true},
		{"inactive", 10, 4, false, false},
		{"negative", 10, -1, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := NewChannelPreference("academy-1", tc.limit, now.Add(-time.Hour))
			policy.Active = tc.active
			got := policy.Evaluate(tc.value, now)
			if got.Allowed != tc.allowed {
				t.Fatalf("allowed=%v want=%v reasons=%v", got.Allowed, tc.allowed, got.Reasons)
			}
			if got.Code != policy.Code {
				t.Fatalf("code=%q want=%q", got.Code, policy.Code)
			}
			if got.ReviewAt.Before(now) {
				t.Fatalf("review time %s is before now", got.ReviewAt)
			}
		})
	}
	base := NewChannelPreference("academy-1", 20, now.Add(-2*time.Hour))
	strict := NewChannelPreference("academy-1", 8, now.Add(-time.Hour))
	merged, err := base.Merge(strict)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if merged.Limit != 8 {
		t.Fatalf("merged limit=%d", merged.Limit)
	}
	revoked, err := merged.Revoke("programme suspended", now)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Active || revoked.Reason == "" {
		t.Fatalf("revoked=%+v", revoked)
	}
	review, err := base.NextReview(14 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("next review: %v", err)
	}
	if !review.Equal(base.EffectiveAt.Add(14 * 24 * time.Hour)) {
		t.Fatalf("review=%s", review)
	}
}

func TestChannelPreferenceLifecycle2(t *testing.T) {
	now := time.Date(2026, 8, 2, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		limit, value    int
		active, allowed bool
	}{
		{"within limit", 10, 4, true, true},
		{"at limit", 10, 10, true, true},
		{"above limit", 10, 11, true, false},
		{"unlimited", 0, 200, true, true},
		{"inactive", 10, 4, false, false},
		{"negative", 10, -1, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := NewChannelPreference("academy-2", tc.limit, now.Add(-time.Hour))
			policy.Active = tc.active
			got := policy.Evaluate(tc.value, now)
			if got.Allowed != tc.allowed {
				t.Fatalf("allowed=%v want=%v reasons=%v", got.Allowed, tc.allowed, got.Reasons)
			}
			if got.Code != policy.Code {
				t.Fatalf("code=%q want=%q", got.Code, policy.Code)
			}
			if got.ReviewAt.Before(now) {
				t.Fatalf("review time %s is before now", got.ReviewAt)
			}
		})
	}
	base := NewChannelPreference("academy-2", 20, now.Add(-2*time.Hour))
	strict := NewChannelPreference("academy-2", 8, now.Add(-time.Hour))
	merged, err := base.Merge(strict)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if merged.Limit != 8 {
		t.Fatalf("merged limit=%d", merged.Limit)
	}
	revoked, err := merged.Revoke("programme suspended", now)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Active || revoked.Reason == "" {
		t.Fatalf("revoked=%+v", revoked)
	}
	review, err := base.NextReview(14 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("next review: %v", err)
	}
	if !review.Equal(base.EffectiveAt.Add(14 * 24 * time.Hour)) {
		t.Fatalf("review=%s", review)
	}
}

func TestChannelPreferenceLifecycle3(t *testing.T) {
	now := time.Date(2026, 8, 3, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		limit, value    int
		active, allowed bool
	}{
		{"within limit", 10, 4, true, true},
		{"at limit", 10, 10, true, true},
		{"above limit", 10, 11, true, false},
		{"unlimited", 0, 200, true, true},
		{"inactive", 10, 4, false, false},
		{"negative", 10, -1, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := NewChannelPreference("academy-3", tc.limit, now.Add(-time.Hour))
			policy.Active = tc.active
			got := policy.Evaluate(tc.value, now)
			if got.Allowed != tc.allowed {
				t.Fatalf("allowed=%v want=%v reasons=%v", got.Allowed, tc.allowed, got.Reasons)
			}
			if got.Code != policy.Code {
				t.Fatalf("code=%q want=%q", got.Code, policy.Code)
			}
			if got.ReviewAt.Before(now) {
				t.Fatalf("review time %s is before now", got.ReviewAt)
			}
		})
	}
	base := NewChannelPreference("academy-3", 20, now.Add(-2*time.Hour))
	strict := NewChannelPreference("academy-3", 8, now.Add(-time.Hour))
	merged, err := base.Merge(strict)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if merged.Limit != 8 {
		t.Fatalf("merged limit=%d", merged.Limit)
	}
	revoked, err := merged.Revoke("programme suspended", now)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Active || revoked.Reason == "" {
		t.Fatalf("revoked=%+v", revoked)
	}
	review, err := base.NextReview(14 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("next review: %v", err)
	}
	if !review.Equal(base.EffectiveAt.Add(14 * 24 * time.Hour)) {
		t.Fatalf("review=%s", review)
	}
}

func TestChannelPreferenceLifecycle4(t *testing.T) {
	now := time.Date(2026, 8, 4, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		limit, value    int
		active, allowed bool
	}{
		{"within limit", 10, 4, true, true},
		{"at limit", 10, 10, true, true},
		{"above limit", 10, 11, true, false},
		{"unlimited", 0, 200, true, true},
		{"inactive", 10, 4, false, false},
		{"negative", 10, -1, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := NewChannelPreference("academy-4", tc.limit, now.Add(-time.Hour))
			policy.Active = tc.active
			got := policy.Evaluate(tc.value, now)
			if got.Allowed != tc.allowed {
				t.Fatalf("allowed=%v want=%v reasons=%v", got.Allowed, tc.allowed, got.Reasons)
			}
			if got.Code != policy.Code {
				t.Fatalf("code=%q want=%q", got.Code, policy.Code)
			}
			if got.ReviewAt.Before(now) {
				t.Fatalf("review time %s is before now", got.ReviewAt)
			}
		})
	}
	base := NewChannelPreference("academy-4", 20, now.Add(-2*time.Hour))
	strict := NewChannelPreference("academy-4", 8, now.Add(-time.Hour))
	merged, err := base.Merge(strict)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if merged.Limit != 8 {
		t.Fatalf("merged limit=%d", merged.Limit)
	}
	revoked, err := merged.Revoke("programme suspended", now)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Active || revoked.Reason == "" {
		t.Fatalf("revoked=%+v", revoked)
	}
	review, err := base.NextReview(14 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("next review: %v", err)
	}
	if !review.Equal(base.EffectiveAt.Add(14 * 24 * time.Hour)) {
		t.Fatalf("review=%s", review)
	}
}

func TestChannelPreferenceLifecycle5(t *testing.T) {
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		limit, value    int
		active, allowed bool
	}{
		{"within limit", 10, 4, true, true},
		{"at limit", 10, 10, true, true},
		{"above limit", 10, 11, true, false},
		{"unlimited", 0, 200, true, true},
		{"inactive", 10, 4, false, false},
		{"negative", 10, -1, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := NewChannelPreference("academy-5", tc.limit, now.Add(-time.Hour))
			policy.Active = tc.active
			got := policy.Evaluate(tc.value, now)
			if got.Allowed != tc.allowed {
				t.Fatalf("allowed=%v want=%v reasons=%v", got.Allowed, tc.allowed, got.Reasons)
			}
			if got.Code != policy.Code {
				t.Fatalf("code=%q want=%q", got.Code, policy.Code)
			}
			if got.ReviewAt.Before(now) {
				t.Fatalf("review time %s is before now", got.ReviewAt)
			}
		})
	}
	base := NewChannelPreference("academy-5", 20, now.Add(-2*time.Hour))
	strict := NewChannelPreference("academy-5", 8, now.Add(-time.Hour))
	merged, err := base.Merge(strict)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if merged.Limit != 8 {
		t.Fatalf("merged limit=%d", merged.Limit)
	}
	revoked, err := merged.Revoke("programme suspended", now)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Active || revoked.Reason == "" {
		t.Fatalf("revoked=%+v", revoked)
	}
	review, err := base.NextReview(14 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("next review: %v", err)
	}
	if !review.Equal(base.EffectiveAt.Add(14 * 24 * time.Hour)) {
		t.Fatalf("review=%s", review)
	}
}

func TestChannelPreferenceLifecycle6(t *testing.T) {
	now := time.Date(2026, 8, 6, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		limit, value    int
		active, allowed bool
	}{
		{"within limit", 10, 4, true, true},
		{"at limit", 10, 10, true, true},
		{"above limit", 10, 11, true, false},
		{"unlimited", 0, 200, true, true},
		{"inactive", 10, 4, false, false},
		{"negative", 10, -1, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := NewChannelPreference("academy-6", tc.limit, now.Add(-time.Hour))
			policy.Active = tc.active
			got := policy.Evaluate(tc.value, now)
			if got.Allowed != tc.allowed {
				t.Fatalf("allowed=%v want=%v reasons=%v", got.Allowed, tc.allowed, got.Reasons)
			}
			if got.Code != policy.Code {
				t.Fatalf("code=%q want=%q", got.Code, policy.Code)
			}
			if got.ReviewAt.Before(now) {
				t.Fatalf("review time %s is before now", got.ReviewAt)
			}
		})
	}
	base := NewChannelPreference("academy-6", 20, now.Add(-2*time.Hour))
	strict := NewChannelPreference("academy-6", 8, now.Add(-time.Hour))
	merged, err := base.Merge(strict)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if merged.Limit != 8 {
		t.Fatalf("merged limit=%d", merged.Limit)
	}
	revoked, err := merged.Revoke("programme suspended", now)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Active || revoked.Reason == "" {
		t.Fatalf("revoked=%+v", revoked)
	}
	review, err := base.NextReview(14 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("next review: %v", err)
	}
	if !review.Equal(base.EffectiveAt.Add(14 * 24 * time.Hour)) {
		t.Fatalf("review=%s", review)
	}
}

func TestChannelPreferenceLifecycle7(t *testing.T) {
	now := time.Date(2026, 8, 7, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		limit, value    int
		active, allowed bool
	}{
		{"within limit", 10, 4, true, true},
		{"at limit", 10, 10, true, true},
		{"above limit", 10, 11, true, false},
		{"unlimited", 0, 200, true, true},
		{"inactive", 10, 4, false, false},
		{"negative", 10, -1, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := NewChannelPreference("academy-7", tc.limit, now.Add(-time.Hour))
			policy.Active = tc.active
			got := policy.Evaluate(tc.value, now)
			if got.Allowed != tc.allowed {
				t.Fatalf("allowed=%v want=%v reasons=%v", got.Allowed, tc.allowed, got.Reasons)
			}
			if got.Code != policy.Code {
				t.Fatalf("code=%q want=%q", got.Code, policy.Code)
			}
			if got.ReviewAt.Before(now) {
				t.Fatalf("review time %s is before now", got.ReviewAt)
			}
		})
	}
	base := NewChannelPreference("academy-7", 20, now.Add(-2*time.Hour))
	strict := NewChannelPreference("academy-7", 8, now.Add(-time.Hour))
	merged, err := base.Merge(strict)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if merged.Limit != 8 {
		t.Fatalf("merged limit=%d", merged.Limit)
	}
	revoked, err := merged.Revoke("programme suspended", now)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Active || revoked.Reason == "" {
		t.Fatalf("revoked=%+v", revoked)
	}
	review, err := base.NextReview(14 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("next review: %v", err)
	}
	if !review.Equal(base.EffectiveAt.Add(14 * 24 * time.Hour)) {
		t.Fatalf("review=%s", review)
	}
}
