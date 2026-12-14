package service

import (
	"context"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
)

func (s *Service) CreateRelease(ctx context.Context, projectID, name, description string, status domain.ReleaseStatus) (domain.Release, error) {
	if err := (domain.Release{Name: name, Status: status}).Validate(); err != nil {
		return domain.Release{}, invalid("%s", err)
	}
	release, err := s.store.Releases.Create(ctx, projectID, name, description, status)
	if err != nil {
		return domain.Release{}, err
	}
	s.audit(ctx, "create", "release", release.ID)
	return release, nil
}

func (s *Service) ListReleases(ctx context.Context, projectID string, status domain.ReleaseStatus) ([]domain.Release, error) {
	return s.store.Releases.List(ctx, projectID, status)
}

func (s *Service) GetRelease(ctx context.Context, releaseID string) (domain.Release, error) {
	return s.store.Releases.Get(ctx, releaseID)
}

func (s *Service) UpdateRelease(ctx context.Context, releaseID, name, description string, status domain.ReleaseStatus) (domain.Release, error) {
	rel := domain.Release{ID: releaseID, Name: name, Description: description, Status: status}
	if err := rel.Validate(); err != nil {
		return domain.Release{}, invalid("%s", err)
	}
	updated, err := s.store.Releases.Update(ctx, rel)
	if err != nil {
		return domain.Release{}, err
	}
	s.audit(ctx, "update", "release", releaseID)
	return updated, nil
}

func (s *Service) DeleteRelease(ctx context.Context, releaseID string) error {
	if err := s.store.Releases.Delete(ctx, releaseID); err != nil {
		return err
	}
	s.audit(ctx, "delete", "release", releaseID)
	return nil
}

// ReleaseRollup returns a Release's aggregated pass rate/run count across
// every Run belonging to any of its Test Plans (introduce-release-test-plan
// design.md D5) — a single store-level aggregate query, never a
// client-side per-Test-Plan fetch loop.
func (s *Service) ReleaseRollup(ctx context.Context, releaseID string) (domain.Rollup, error) {
	return s.store.Releases.Rollup(ctx, releaseID)
}
