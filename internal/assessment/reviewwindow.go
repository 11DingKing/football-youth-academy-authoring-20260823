package assessment

import (
	"errors"
	"fmt"
	"time"
)

type ReviewWindow struct {
	Code        string
	Active      bool
	EffectiveAt time.Time
	Limit       int
	Reason      string
}

func NewReviewWindow(code string, limit int, now time.Time) ReviewWindow {
	return ReviewWindow{Code: code, Active: true, EffectiveAt: now, Limit: limit}
}
func (r ReviewWindow) Validate(now time.Time) error {
	if !r.Active {
		return errors.New("policy inactive")
	}
	if r.Code == "" {
		return errors.New("policy code required")
	}
	if r.EffectiveAt.After(now) {
		return fmt.Errorf("policy not effective until %s", r.EffectiveAt.Format(time.RFC3339))
	}
	if r.Limit < 0 {
		return errors.New("negative policy limit")
	}
	return nil
}
func (r ReviewWindow) Allows(value int) bool {
	return r.Active && value >= 0 && (r.Limit == 0 || value <= r.Limit)
}
func (r ReviewWindow) Describe() string { return fmt.Sprintf("%s:%d:%t", r.Code, r.Limit, r.Active) }

type ReviewWindowDecision struct {
	Allowed   bool
	Code      string
	Remaining int
	ReviewAt  time.Time
	Reasons   []string
}

func (r ReviewWindow) Evaluate(value int, now time.Time) ReviewWindowDecision {
	decision := ReviewWindowDecision{Code: r.Code, Remaining: r.Limit - value, ReviewAt: r.EffectiveAt.Add(30 * 24 * time.Hour)}
	if err := r.Validate(now); err != nil {
		decision.Reasons = append(decision.Reasons, err.Error())
		return decision
	}
	if value < 0 {
		decision.Reasons = append(decision.Reasons, "negative observed value")
		return decision
	}
	if r.Limit > 0 && value > r.Limit {
		decision.Reasons = append(decision.Reasons, fmt.Sprintf("limit %d exceeded by %d", r.Limit, value-r.Limit))
		return decision
	}
	decision.Allowed = true
	if decision.Remaining < 0 {
		decision.Remaining = 0
	}
	return decision
}

func (r ReviewWindow) Merge(other ReviewWindow) (ReviewWindow, error) {
	if r.Code != other.Code {
		return ReviewWindow{}, errors.New("policy codes differ")
	}
	if !r.Active || !other.Active {
		return ReviewWindow{}, errors.New("inactive policy cannot merge")
	}
	merged := r
	if other.EffectiveAt.After(merged.EffectiveAt) {
		merged.EffectiveAt = other.EffectiveAt
	}
	if merged.Limit == 0 || (other.Limit > 0 && other.Limit < merged.Limit) {
		merged.Limit = other.Limit
	}
	if other.Reason != "" {
		merged.Reason = other.Reason
	}
	return merged, nil
}

func (r ReviewWindow) Revoke(reason string, at time.Time) (ReviewWindow, error) {
	if !r.Active {
		return ReviewWindow{}, errors.New("policy already inactive")
	}
	if reason == "" {
		return ReviewWindow{}, errors.New("revocation reason required")
	}
	r.Active = false
	r.Reason = reason
	r.EffectiveAt = at
	return r, nil
}

func (r ReviewWindow) NextReview(period time.Duration) (time.Time, error) {
	if period <= 0 {
		return time.Time{}, errors.New("review period must be positive")
	}
	if r.EffectiveAt.IsZero() {
		return time.Time{}, errors.New("effective time required")
	}
	return r.EffectiveAt.Add(period), nil
}
