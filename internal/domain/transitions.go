package domain

func CanPlayerTransition(from, to PlayerStatus) bool {
	switch from {
	case PlayerTrial:
		return to == PlayerActive || to == PlayerSuspended
	case PlayerActive:
		return to == PlayerSuspended || to == PlayerGraduated
	case PlayerSuspended:
		return to == PlayerActive
	default:
		return false
	}
}
func CanSessionTransition(from, to SessionStatus) bool {
	switch from {
	case SessionPlanned:
		return to == SessionOpen || to == SessionCancelled
	case SessionOpen:
		return to == SessionClosed || to == SessionCancelled
	default:
		return false
	}
}
func CanFixtureTransition(from, to FixtureStatus) bool {
	switch from {
	case FixtureDraft:
		return to == FixturePublished || to == FixtureCancelled
	case FixturePublished:
		return to == FixturePlayed || to == FixtureCancelled
	default:
		return false
	}
}
func CanAssessmentTransition(from, to AssessmentStatus) bool {
	switch from {
	case AssessmentDraft:
		return to == AssessmentSubmitted
	case AssessmentSubmitted:
		return to == AssessmentApproved || to == AssessmentReturned
	case AssessmentReturned:
		return to == AssessmentSubmitted
	default:
		return false
	}
}
func CanCaseTransition(from, to SafeguardingStatus) bool {
	switch from {
	case CaseOpen:
		return to == CaseInvestigating || to == CaseEscalated
	case CaseInvestigating:
		return to == CaseResolved || to == CaseEscalated
	default:
		return false
	}
}
