package service

import (
	"context"
	"fmt"
	"time"

	"github.com/11DingKing/football-youth-academy/internal/domain"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

type WorkflowService struct{ Store repository.WorkflowStore }

func NewWorkflowService(db repository.Repositories) WorkflowService {
	return WorkflowService{Store: repository.WorkflowStore{DB: db.DB}}
}
func (s WorkflowService) OpenPlayerEnrollment(ctx context.Context, id, schoolID, actor, requestID string) error {
	return s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: id, Kind: "player_enrollment", OwnerID: schoolID, State: "trial", Payload: "{}"}, actor, requestID)
}
func (s WorkflowService) ActivateEnrollment(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionAfterDependencies(ctx, id, "trial", "active", "eligibility", version, actor, requestID)
}
func (s WorkflowService) CreateTrainingCycle(ctx context.Context, id, coachID string, capacity int, actor, requestID string) error {
	if capacity < 1 {
		return domain.ErrCapacity
	}
	return s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: id, Kind: "training_cycle", OwnerID: coachID, State: "planned", Capacity: capacity, Payload: "{}"}, actor, requestID)
}
func (s WorkflowService) ReserveTrainingPlace(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.Reserve(ctx, id, 1, version, actor, requestID)
}
func (s WorkflowService) CloseAttendance(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionAfterDependencies(ctx, id, "open", "closed", "attendance", version, actor, requestID)
}
func (s WorkflowService) CreateFixturePlan(ctx context.Context, id, coachID string, capacity int, actor, requestID string) error {
	return s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: id, Kind: "fixture", OwnerID: coachID, State: "draft", Capacity: capacity, Payload: "{}"}, actor, requestID)
}
func (s WorkflowService) SelectFixturePlayer(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.Reserve(ctx, id, 1, version, actor, requestID)
}
func (s WorkflowService) PublishFixture(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionAfterDependencies(ctx, id, "draft", "published", "school_release", version, actor, requestID)
}
func (s WorkflowService) ReportMatch(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionWithEvent(ctx, id, "published", "played", version, actor, requestID)
}
func (s WorkflowService) DraftAssessment(ctx context.Context, id, coachID string, actor, requestID string) error {
	return s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: id, Kind: "assessment", OwnerID: coachID, State: "draft", Payload: "{}"}, actor, requestID)
}
func (s WorkflowService) SubmitAssessment(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionWithEvent(ctx, id, "draft", "submitted", version, actor, requestID)
}
func (s WorkflowService) ApproveModeration(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionAfterDependencies(ctx, id, "submitted", "approved", "moderation", version, actor, requestID)
}
func (s WorkflowService) GraduatePlayer(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionAfterDependencies(ctx, id, "active", "graduated", "assessment", version, actor, requestID)
}
func (s WorkflowService) OpenSafeguarding(ctx context.Context, id, leadID string, actor, requestID string) error {
	return s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: id, Kind: "safeguarding", OwnerID: leadID, State: "open", Payload: "{}"}, actor, requestID)
}
func (s WorkflowService) StartSafeguardingInvestigation(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionWithEvent(ctx, id, "open", "investigating", version, actor, requestID)
}
func (s WorkflowService) ResolveSafeguarding(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionAfterDependencies(ctx, id, "investigating", "resolved", "wellbeing_followup", version, actor, requestID)
}
func (s WorkflowService) OpenCoachAccreditation(ctx context.Context, id, coachID string, actor, requestID string) error {
	return s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: id, Kind: "coach_accreditation", OwnerID: coachID, State: "pending", Payload: "{}"}, actor, requestID)
}
func (s WorkflowService) ApproveCoachAccreditation(ctx context.Context, id string, version int, actor, requestID string) error {
	return s.Store.TransitionAfterDependencies(ctx, id, "pending", "approved", "credential_check", version, actor, requestID)
}
func (s WorkflowService) ClaimOperationalJob(ctx context.Context, id, holder string, ttl time.Duration) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("claim cancelled: %w", err)
	}
	return s.Store.ClaimLease(ctx, id, holder, ttl)
}
func (s WorkflowService) FinishOperationalJob(ctx context.Context, id, holder string, generation int) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("finish cancelled: %w", err)
	}
	return s.Store.CompleteLease(ctx, id, holder, generation)
}
