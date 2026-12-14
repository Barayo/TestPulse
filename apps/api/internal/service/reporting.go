package service

import (
	"context"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
)

// FlakyCases returns every currently-flaky case in a project
// (add-flaky-test-detection).
func (s *Service) FlakyCases(ctx context.Context, projectID string) ([]domain.FlakyCase, error) {
	return s.store.Cases.FlakyCases(ctx, projectID)
}

// ProjectStatusSummary returns the project-wide run item status breakdown
// across every run, open and closed (add-project-reports-page).
func (s *Service) ProjectStatusSummary(ctx context.Context, projectID string) (domain.ProjectStatusSummary, error) {
	return s.store.Runs.ProjectStatusSummary(ctx, projectID)
}
