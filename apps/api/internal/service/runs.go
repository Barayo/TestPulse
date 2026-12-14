package service

import (
	"context"
	"time"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
	"github.com/Barayo/TestPulse/apps/api/internal/store"
)

// expandCaseIntoSpecs turns one case id into one-or-more store.RunItemSpec
// (add-parameterized-cases design.md D5): a case with no parameter rows
// contributes a single bare spec, reproducing today's exact behavior; a
// case with N rows contributes N specs, each row's Name used as both the
// item's TestName (display) and TestDataRowName (substitution lookup).
func (s *Service) expandCaseIntoSpecs(ctx context.Context, caseID string) ([]store.RunItemSpec, error) {
	c, err := s.store.Cases.Get(ctx, caseID)
	if err != nil {
		return nil, err
	}
	if c.Content.Parameters == nil || len(c.Content.Parameters.Rows) == 0 {
		return []store.RunItemSpec{{CaseID: caseID}}, nil
	}
	specs := make([]store.RunItemSpec, len(c.Content.Parameters.Rows))
	for i, row := range c.Content.Parameters.Rows {
		name := row["Name"]
		specs[i] = store.RunItemSpec{CaseID: caseID, TestName: name, TestDataRowName: name}
	}
	return specs, nil
}

func (s *Service) CreateRun(ctx context.Context, projectID string, in RunInput) (domain.Run, error) {
	if in.Name == "" {
		return domain.Run{}, invalid("name is required")
	}
	caseIDs := in.CaseIDs
	if in.SuiteID != "" {
		suiteProjectID, err := s.store.Suites.ProjectID(ctx, in.SuiteID)
		if err != nil {
			return domain.Run{}, err
		}
		if suiteProjectID != projectID {
			return domain.Run{}, invalid("suite belongs to a different project")
		}
		suite, err := s.store.Suites.Get(ctx, in.SuiteID)
		if err != nil {
			return domain.Run{}, err
		}
		caseIDs = append(caseIDs, suite.CaseIDs...)
	}
	if in.TestPlanID != "" {
		plan, err := s.store.TestPlans.Get(ctx, in.TestPlanID)
		if err != nil {
			return domain.Run{}, err
		}
		if plan.ProjectID != projectID {
			return domain.Run{}, invalid("test plan belongs to a different project")
		}
	}
	// Dedupe while preserving order.
	seen := map[string]bool{}
	unique := make([]string, 0, len(caseIDs))
	for _, id := range caseIDs {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	// Every case ID -- whether supplied directly or pulled in via the
	// suite -- must belong to this project. Checked here rather than
	// trusted from the suite, since suite membership itself doesn't
	// enforce single-project cases (AddCaseToSuite has no such check).
	// Resolved in one batched query rather than one round trip per id
	// (#180) -- CaseKeys/CaseIDs had no length cap, so an ordinary
	// runCreate-holding actor could otherwise trigger thousands of
	// sequential DB round trips in a single request.
	caseProjectIDs, err := s.store.Cases.ProjectIDs(ctx, unique)
	if err != nil {
		return domain.Run{}, err
	}
	for _, id := range unique {
		caseProjectID, ok := caseProjectIDs[id]
		if !ok {
			return domain.Run{}, store.ErrNotFound
		}
		if caseProjectID != projectID {
			return domain.Run{}, invalid("case belongs to a different project")
		}
	}
	// Each unique case id expands to one-or-more specs (add-parameterized-cases
	// D5) — a non-parameterized case contributes exactly one bare spec, so
	// this is a no-op multiplier for the overwhelming majority of runs.
	var specs []store.RunItemSpec
	for _, id := range unique {
		caseSpecs, err := s.expandCaseIntoSpecs(ctx, id)
		if err != nil {
			return domain.Run{}, err
		}
		specs = append(specs, caseSpecs...)
	}
	run, err := s.store.Runs.CreateWithSpecs(ctx, projectID, in.Name, in.SuiteID, in.TestPlanID, in.Configuration, specs)
	if err != nil {
		return domain.Run{}, err
	}
	s.audit(ctx, "create", "run", run.ID)
	return run, nil
}

func (s *Service) GetRun(ctx context.Context, runID string) (domain.Run, error) {
	return s.store.Runs.Get(ctx, runID)
}

func (s *Service) ListRuns(ctx context.Context, projectID string) ([]domain.Run, error) {
	return s.store.Runs.List(ctx, projectID)
}

// ListRunsPage is ListRuns, cursor-paginated (add-cursor-pagination) —
// backs GET /projects/{projectKey}/runs. ListRuns itself is untouched and
// keeps serving any caller that needs the complete, unbounded set.
func (s *Service) ListRunsPage(ctx context.Context, projectID, cursor string, limit int) ([]domain.Run, string, error) {
	return s.store.Runs.ListPage(ctx, projectID, cursor, limit)
}

// ListRunsByTestPlan returns the runs scoped to a single Test Plan
// (introduce-release-test-plan spec: "Runs may be listed filtered to a
// single Test Plan").
func (s *Service) ListRunsByTestPlan(ctx context.Context, testPlanID string) ([]domain.Run, error) {
	return s.store.Runs.ListByTestPlan(ctx, testPlanID)
}

// CoverageMatrix pivots a Test Plan's runs and their items into a case ×
// configuration matrix (add-run-configurations, #129, design.md D2): one
// batched ItemsByRunIDs call regardless of how many runs the plan has,
// then an in-memory pivot — never N per-run fetches from the caller.
func (s *Service) CoverageMatrix(ctx context.Context, testPlanID string) (domain.CoverageMatrix, error) {
	runs, err := s.store.Runs.ListByTestPlan(ctx, testPlanID)
	if err != nil {
		return domain.CoverageMatrix{}, err
	}

	configurations := make([]domain.CoverageMatrixConfiguration, len(runs))
	runIDs := make([]string, len(runs))
	for i, run := range runs {
		label := run.Name
		if run.Configuration != nil && *run.Configuration != "" {
			label = *run.Configuration
		}
		configurations[i] = domain.CoverageMatrixConfiguration{RunKey: run.Key, Label: label}
		runIDs[i] = run.ID
	}
	runKeyByID := make(map[string]string, len(runs))
	for _, run := range runs {
		runKeyByID[run.ID] = run.Key
	}

	items, err := s.store.Runs.ItemsByRunIDs(ctx, runIDs)
	if err != nil {
		return domain.CoverageMatrix{}, err
	}

	cases := []domain.CoverageMatrixCase{}
	caseRowByKey := map[string]int{}
	for _, item := range items {
		rowIdx, ok := caseRowByKey[item.CaseKey]
		if !ok {
			rowIdx = len(cases)
			caseRowByKey[item.CaseKey] = rowIdx
			cases = append(cases, domain.CoverageMatrixCase{
				CaseKey: item.CaseKey,
				Title:   item.Content.Title,
				Cells:   map[string]domain.CoverageMatrixCell{},
			})
		}
		runKey := runKeyByID[item.RunID]
		cases[rowIdx].Cells[runKey] = domain.CoverageMatrixCell{
			RunItemKey: item.ID,
			Status:     item.CurrentStatus,
		}
	}

	return domain.CoverageMatrix{Configurations: configurations, Cases: cases}, nil
}

// CloseRun seals a run: subsequent run-item mutations are rejected until
// it's reopened. Authorization (runRecordResult permission) is enforced by
// requirePermission at the routing layer, not here (add-run-lifecycle-status
// design.md D2).
func (s *Service) CloseRun(ctx context.Context, runID string) error {
	if err := s.store.Runs.Close(ctx, runID); err != nil {
		return err
	}
	s.audit(ctx, "close", "run", runID)
	// Fires regardless of the run's final pass rate (design.md D-open-
	// questions: resolved as "always fire" — a 100%-pass close is still
	// useful go/no-go signal).
	if run, err := s.store.Runs.Get(ctx, runID); err == nil {
		go s.dispatchWebhooks(context.WithoutCancel(ctx), run.ProjectID, webhookEvent{
			Event:     "run.closed",
			EntityKey: run.Key,
			Title:     run.Name,
			Timestamp: time.Now(),
		})
	}
	return nil
}

// DeleteRun permanently removes a run and everything scoped to it
// (add-data-retention design.md D1) — a thin passthrough, the FK cascade
// does the real work.
func (s *Service) DeleteRun(ctx context.Context, runID string) error {
	if err := s.store.Runs.Delete(ctx, runID); err != nil {
		return err
	}
	s.audit(ctx, "delete", "run", runID)
	return nil
}

// ReopenRun returns a closed run to open. Authorization (manageProject
// permission) is enforced by requirePermission at the routing layer.
func (s *Service) ReopenRun(ctx context.Context, runID string) error {
	if err := s.store.Runs.Reopen(ctx, runID); err != nil {
		return err
	}
	s.audit(ctx, "reopen", "run", runID)
	return nil
}

// ArchiveRun hides a run from the project's active run list
// (auto-archive-runs design.md D2) — reversible, no status precondition,
// no webhook dispatch (not one of add-run-notifications' events).
func (s *Service) ArchiveRun(ctx context.Context, runID string) error {
	if err := s.store.Runs.Archive(ctx, runID); err != nil {
		return err
	}
	s.audit(ctx, "archive", "run", runID)
	return nil
}

// UnarchiveRun returns an archived run to the active run list.
func (s *Service) UnarchiveRun(ctx context.Context, runID string) error {
	if err := s.store.Runs.Unarchive(ctx, runID); err != nil {
		return err
	}
	s.audit(ctx, "unarchive", "run", runID)
	return nil
}
