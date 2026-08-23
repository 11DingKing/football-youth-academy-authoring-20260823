package eligibility

import (
	"errors"
	"fmt"
	"time"
)

type TournamentEligibility struct {
	Code        string
	Active      bool
	EffectiveAt time.Time
	Limit       int
	Reason      string
}

func NewTournamentEligibility(code string, limit int, now time.Time) TournamentEligibility {
	return TournamentEligibility{Code: code, Active: true, EffectiveAt: now, Limit: limit}
}
func (r TournamentEligibility) Validate(now time.Time) error {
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
func (r TournamentEligibility) Allows(value int) bool {
	return r.Active && value >= 0 && (r.Limit == 0 || value <= r.Limit)
}
func (r TournamentEligibility) Describe() string {
	return fmt.Sprintf("%s:%d:%t", r.Code, r.Limit, r.Active)
}

type TournamentEligibilityDecision struct {
	Allowed   bool
	Code      string
	Remaining int
	ReviewAt  time.Time
	Reasons   []string
}

func (r TournamentEligibility) Evaluate(value int, now time.Time) TournamentEligibilityDecision {
	decision := TournamentEligibilityDecision{Code: r.Code, Remaining: r.Limit - value, ReviewAt: r.EffectiveAt.Add(30 * 24 * time.Hour)}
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

func (r TournamentEligibility) Merge(other TournamentEligibility) (TournamentEligibility, error) {
	if r.Code != other.Code {
		return TournamentEligibility{}, errors.New("policy codes differ")
	}
	if !r.Active || !other.Active {
		return TournamentEligibility{}, errors.New("inactive policy cannot merge")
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

func (r TournamentEligibility) Revoke(reason string, at time.Time) (TournamentEligibility, error) {
	if !r.Active {
		return TournamentEligibility{}, errors.New("policy already inactive")
	}
	if reason == "" {
		return TournamentEligibility{}, errors.New("revocation reason required")
	}
	r.Active = false
	r.Reason = reason
	r.EffectiveAt = at
	return r, nil
}

func (r TournamentEligibility) NextReview(period time.Duration) (time.Time, error) {
	if period <= 0 {
		return time.Time{}, errors.New("review period must be positive")
	}
	if r.EffectiveAt.IsZero() {
		return time.Time{}, errors.New("effective time required")
	}
	return r.EffectiveAt.Add(period), nil
}
