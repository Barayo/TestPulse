package service

import (
	"context"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
)

func (s *Service) CreateSuite(ctx context.Context, projectID, name string) (domain.Suite, error) {
	if name == "" {
		return domain.Suite{}, invalid("name is required")
	}
	suite, err := s.store.Suites.Create(ctx, projectID, name)
	if err != nil {
		return domain.Suite{}, err
	}
	s.audit(ctx, "create", "suite", suite.ID)
	return suite, nil
}

func (s *Service) ListSuites(ctx context.Context, projectID string) ([]domain.Suite, error) {
	return s.store.Suites.List(ctx, projectID)
}

// ListSuitesPage is ListSuites, cursor-paginated (add-cursor-pagination) —
// backs GET /projects/{projectKey}/suites. ListSuites itself is untouched.
func (s *Service) ListSuitesPage(ctx context.Context, projectID, cursor string, limit int) ([]domain.Suite, string, error) {
	return s.store.Suites.ListPage(ctx, projectID, cursor, limit)
}

func (s *Service) GetSuite(ctx context.Context, suiteID string) (domain.Suite, error) {
	return s.store.Suites.Get(ctx, suiteID)
}

func (s *Service) RenameSuite(ctx context.Context, suiteID, name string) (domain.Suite, error) {
	if name == "" {
		return domain.Suite{}, invalid("name is required")
	}
	suite, err := s.store.Suites.Rename(ctx, suiteID, name)
	if err != nil {
		return domain.Suite{}, err
	}
	s.audit(ctx, "rename", "suite", suiteID)
	return suite, nil
}

func (s *Service) DeleteSuite(ctx context.Context, suiteID string) error {
	if err := s.store.Suites.Delete(ctx, suiteID); err != nil {
		return err
	}
	s.audit(ctx, "delete", "suite", suiteID)
	return nil
}

// SuiteTrend returns a suite's pass-rate trend across its closed runs
// (add-suite-pass-rate-trend), optionally including its current open run
// as a trailing point (add-suite-run-breakdown-trend).
func (s *Service) SuiteTrend(ctx context.Context, suiteID string, includeOpen bool) (domain.SuiteTrend, error) {
	return s.store.Suites.Trend(ctx, suiteID, includeOpen)
}

func (s *Service) AddCaseToSuite(ctx context.Context, suiteID, caseID string) error {
	suiteProjectID, err := s.store.Suites.ProjectID(ctx, suiteID)
	if err != nil {
		return err
	}
	caseProjectID, err := s.store.Cases.ProjectID(ctx, caseID)
	if err != nil {
		return err
	}
	if caseProjectID != suiteProjectID {
		return invalid("case belongs to a different project")
	}
	if err := s.store.Suites.AddCase(ctx, suiteID, caseID); err != nil {
		return err
	}
	s.audit(ctx, "add_case", "suite", suiteID)
	return nil
}

func (s *Service) RemoveCaseFromSuite(ctx context.Context, suiteID, caseID string) error {
	if err := s.store.Suites.RemoveCase(ctx, suiteID, caseID); err != nil {
		return err
	}
	s.audit(ctx, "remove_case", "suite", suiteID)
	return nil
}
