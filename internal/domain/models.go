package domain

import "time"

type PlayerStatus string

const (
	PlayerTrial     PlayerStatus = "trial"
	PlayerActive    PlayerStatus = "active"
	PlayerSuspended PlayerStatus = "suspended"
	PlayerGraduated PlayerStatus = "graduated"
)

type SessionStatus string

const (
	SessionPlanned   SessionStatus = "planned"
	SessionOpen      SessionStatus = "open"
	SessionClosed    SessionStatus = "closed"
	SessionCancelled SessionStatus = "cancelled"
)

type FixtureStatus string

const (
	FixtureDraft     FixtureStatus = "draft"
	FixturePublished FixtureStatus = "published"
	FixturePlayed    FixtureStatus = "played"
	FixtureCancelled FixtureStatus = "cancelled"
)

type AssessmentStatus string

const (
	AssessmentDraft     AssessmentStatus = "draft"
	AssessmentSubmitted AssessmentStatus = "submitted"
	AssessmentApproved  AssessmentStatus = "approved"
	AssessmentReturned  AssessmentStatus = "returned"
)

type SafeguardingStatus string

const (
	CaseOpen          SafeguardingStatus = "open"
	CaseInvestigating SafeguardingStatus = "investigating"
	CaseResolved      SafeguardingStatus = "resolved"
	CaseEscalated     SafeguardingStatus = "escalated"
)

type Player struct {
	ID, SchoolID, Name string
	BirthDate          time.Time
	Status             PlayerStatus
	Version            int
	CreatedAt          time.Time
}
type TrainingSession struct {
	ID, Venue         string
	StartsAt, EndsAt  time.Time
	Status            SessionStatus
	Capacity, Version int
}
type Fixture struct {
	ID, Opponent  string
	StartsAt      time.Time
	Status        FixtureStatus
	RosterVersion int
}
type Assessment struct {
	ID, PlayerID, CoachID string
	Score                 int
	Status                AssessmentStatus
	Version               int
}
type SafeguardingCase struct {
	ID, PlayerID, Summary string
	Status                SafeguardingStatus
	OwnerID               string
	Version               int
}
type Coach struct {
	ID, Name        string
	AccreditedUntil time.Time
	Active          bool
	Version         int
}
