package service

import (
	"context"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
)

func (s *Service) CreateTestPlan(ctx context.Context, projectID, releaseID, name, description string) (domain.TestPlan, error) {
	if err := (domain.TestPlan{Name: name, ReleaseID: releaseID}).Validate(); err != nil {
		return domain.TestPlan{}, invalid("%s", err)
	}
	plan, err := s.store.TestPlans.Create(ctx, projectID, releaseID, name, description)
	if err != nil {
		return domain.TestPlan{}, err
	}
	s.audit(ctx, "create", "test_plan", plan.ID)
	return plan, nil
}

func (s *Service) ListTestPlans(ctx context.Context, releaseID string) ([]domain.TestPlan, error) {
	return s.store.TestPlans.ListByRelease(ctx, releaseID)
}

// ListTestPlansByProject returns every test plan across all of a project's
// releases — populates the run-creation Test Plan picker in one request,
// not an N+1 releases-then-plans client-side fetch loop.
func (s *Service) ListTestPlansByProject(ctx context.Context, projectID string) ([]domain.TestPlan, error) {
	return s.store.TestPlans.ListByProject(ctx, projectID)
}

func (s *Service) GetTestPlan(ctx context.Context, testPlanID string) (domain.TestPlan, error) {
	return s.store.TestPlans.Get(ctx, testPlanID)
}

func (s *Service) UpdateTestPlan(ctx context.Context, testPlanID, name, description string) (domain.TestPlan, error) {
	plan := domain.TestPlan{ID: testPlanID, Name: name, Description: description}
	if err := plan.Validate(); err != nil {
		return domain.TestPlan{}, invalid("%s", err)
	}
	updated, err := s.store.TestPlans.Update(ctx, plan)
	if err != nil {
		return domain.TestPlan{}, err
	}
	s.audit(ctx, "update", "test_plan", testPlanID)
	return updated, nil
}

func (s *Service) DeleteTestPlan(ctx context.Context, testPlanID string) error {
	if err := s.store.TestPlans.Delete(ctx, testPlanID); err != nil {
		return err
	}
	s.audit(ctx, "delete", "test_plan", testPlanID)
	return nil
}

// TestPlanRollup returns a Test Plan's aggregated pass rate/run count
// across its Runs (design.md D5) — a single store-level aggregate query.
func (s *Service) TestPlanRollup(ctx context.Context, testPlanID string) (domain.Rollup, error) {
	return s.store.TestPlans.Rollup(ctx, testPlanID)
}
