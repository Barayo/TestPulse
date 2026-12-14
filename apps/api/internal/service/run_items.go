package service

import (
	"context"
	"time"

	"github.com/Barayo/TestPulse/apps/api/internal/attachmentimage"
	"github.com/Barayo/TestPulse/apps/api/internal/domain"
	"github.com/Barayo/TestPulse/apps/api/internal/store"
)

// AddRunItem adds a case to an open run — returning one item id per
// spec its case expanded into (add-parameterized-cases D5): a
// non-parameterized case returns a single-element slice, exactly one
// item as before this capability existed; a parameterized case returns
// one id per data row.
func (s *Service) AddRunItem(ctx context.Context, runID, caseID string) ([]string, error) {
	if caseID == "" {
		return nil, invalid("caseId is required")
	}
	runProjectID, err := s.store.Runs.ProjectID(ctx, runID)
	if err != nil {
		return nil, err
	}
	caseProjectID, err := s.store.Cases.ProjectID(ctx, caseID)
	if err != nil {
		return nil, err
	}
	if caseProjectID != runProjectID {
		return nil, invalid("case belongs to a different project")
	}
	specs, err := s.expandCaseIntoSpecs(ctx, caseID)
	if err != nil {
		return nil, err
	}
	ids, err := s.store.Runs.AddItemSpecs(ctx, runID, specs)
	if err != nil {
		return nil, runClosedAsConflict(err)
	}
	s.audit(ctx, "add_item", "run", runID)
	return ids, nil
}

func (s *Service) RunItems(ctx context.Context, runID, assignee string) ([]domain.RunItem, error) {
	return s.store.Runs.Items(ctx, runID, assignee)
}

// RunItemsPage is RunItems, cursor-paginated (add-cursor-pagination) —
// backs GET /runs/{runKey}/items. RunItems itself is untouched and keeps
// serving run comparison, which needs both runs' complete item sets.
func (s *Service) RunItemsPage(ctx context.Context, runID, assignee, cursor string, limit int) ([]domain.RunItem, string, error) {
	return s.store.Runs.ItemsPage(ctx, runID, assignee, cursor, limit)
}

// RunItemsJiraLinked returns a run's items with a non-null jiraIssueKey
// (add-jira-connector) — the "jiraLinked=true" filter on the run-items
// endpoint.
func (s *Service) RunItemsJiraLinked(ctx context.Context, runID string) ([]domain.RunItem, error) {
	return s.store.Runs.ItemsJiraLinked(ctx, runID)
}

// RecordResult resolves the result's actor from the authenticated caller
// when the client omits one, and always records the real actor's kind/ref
// alongside whatever display name ends up on the result — even when the
// client supplies an explicit override (link-result-actor-to-identity D2).
// A request with no resolved Actor in context (reachable only if this were
// ever called ahead of auth middleware) falls back to "unknown" rather than
// panicking.
func (s *Service) RecordResult(ctx context.Context, itemID string, res domain.NewResult) (domain.Result, error) {
	if err := res.Validate(); err != nil {
		return domain.Result{}, invalid("%s", err)
	}
	if err := s.checkAssigneeRestriction(ctx, itemID); err != nil {
		return domain.Result{}, err
	}

	// Two paths (add-step-level-results, design.md): a caller-supplied
	// StepResults is used verbatim as this result's snapshot and then
	// synced into the item's live carry-forward state (below, after the
	// result is created); an omitted one means the interactive UI already
	// persisted steps incrementally, so the item's *current* live state is
	// what gets snapshotted — and is left untouched afterward (carry
	// forward, not reset).
	suppliedStepResults := len(res.StepResults) > 0
	if suppliedStepResults {
		if err := s.checkStepIndicesInBounds(ctx, itemID, res.StepResults); err != nil {
			return domain.Result{}, err
		}
	} else {
		live, err := s.store.Runs.StepStates(ctx, itemID)
		if err != nil {
			return domain.Result{}, err
		}
		res.StepResults = live
	}

	for i, a := range res.Attachments {
		contentType, err := attachmentimage.ValidateUpload(a.Data)
		if err != nil {
			return domain.Result{}, invalid("%s", err)
		}
		// The client-declared content type is untrusted — store what was
		// actually sniffed from the bytes, never what the caller claimed.
		res.Attachments[i].ContentType = contentType
	}

	actorKind := domain.ResultActorUnknown
	actorRefID := ""
	if actor, ok := domain.ActorFromContext(ctx); ok {
		actorKind = domain.ResultActorKind(actor.Kind)
		actorRefID = actor.ID
		if res.Actor == "" {
			res.Actor = actor.DisplayName
		}
	} else if res.Actor == "" {
		return domain.Result{}, invalid("actor is required")
	}

	result, err := s.store.Runs.AppendResult(ctx, itemID, res, actorKind, actorRefID)
	if err != nil {
		return domain.Result{}, attachmentErrorAsInvalid(err)
	}
	if suppliedStepResults {
		// Keep the item's live, carry-forward state consistent with what
		// was just reported, so a later retest builds on it rather than
		// stale prior marks (design.md).
		for _, sr := range res.StepResults {
			if _, err := s.store.Runs.SetStepState(ctx, itemID, sr.StepIndex, sr.Verdict); err != nil {
				return domain.Result{}, err
			}
		}
	}
	s.audit(ctx, "record_result", "run_item", itemID)
	if result.Verdict == domain.VerdictFailed || result.Verdict == domain.VerdictBlocked {
		if projectID, caseKey, title, err := s.store.Runs.ItemSummary(ctx, itemID); err == nil {
			go s.dispatchWebhooks(context.WithoutCancel(ctx), projectID, webhookEvent{
				Event:     "result." + string(result.Verdict),
				EntityKey: caseKey,
				Title:     title,
				Timestamp: time.Now(),
			})
		}
	}
	return result, nil
}

// checkStepIndicesInBounds rejects any stepResults entry whose StepIndex
// falls outside itemID's pinned step count (add-step-level-results) — a
// client/security-relevant boundary re-validated server-side, never
// trusted from the request alone.
func (s *Service) checkStepIndicesInBounds(ctx context.Context, itemID string, stepResults []domain.StepResult) error {
	count, err := s.store.Runs.ItemStepCount(ctx, itemID)
	if err != nil {
		return err
	}
	for _, sr := range stepResults {
		if sr.StepIndex >= count {
			return invalid("step index %d is out of bounds (item has %d steps)", sr.StepIndex, count)
		}
	}
	return nil
}

// SetStepResult marks one step's verdict, independent of the item's
// overall verdict (add-step-level-results) — persisted immediately, not
// batched with RecordResult. Subject to the same assignee-restriction gate
// as recording a result, since this is the same execution surface.
func (s *Service) SetStepResult(ctx context.Context, itemID string, stepIndex int, verdict domain.Verdict) (domain.StepResult, error) {
	sr := domain.StepResult{StepIndex: stepIndex, Verdict: verdict}
	if err := sr.Validate(); err != nil {
		return domain.StepResult{}, invalid("%s", err)
	}
	if err := s.checkAssigneeRestriction(ctx, itemID); err != nil {
		return domain.StepResult{}, err
	}
	if err := s.checkStepIndicesInBounds(ctx, itemID, []domain.StepResult{sr}); err != nil {
		return domain.StepResult{}, err
	}
	return s.store.Runs.SetStepState(ctx, itemID, stepIndex, verdict)
}

func (s *Service) Results(ctx context.Context, itemID string) ([]domain.Result, error) {
	return s.store.Runs.Results(ctx, itemID)
}

func (s *Service) UpdateItem(ctx context.Context, itemID string, upd ItemUpdate) error {
	if upd.Status == nil && upd.AssigneeUserID == nil && upd.AssigneeTeamID == nil {
		return invalid("nothing to update: provide status and/or assignee")
	}
	if upd.Status != nil {
		status, err := domain.ParseStatus(*upd.Status)
		if err != nil {
			return invalid("%s", err)
		}
		if err := s.checkAssigneeRestriction(ctx, itemID); err != nil {
			return err
		}
		if err := s.store.Runs.SetItemStatus(ctx, itemID, status); err != nil {
			return runClosedAsConflict(err)
		}
	}
	if upd.AssigneeUserID != nil || upd.AssigneeTeamID != nil {
		projectID, err := s.ProjectIDForItem(ctx, itemID)
		if err != nil {
			return err
		}
		membership, err := s.ProjectMembership(ctx, projectID)
		if err != nil {
			return err
		}
		if upd.AssigneeUserID != nil {
			if !isProjectMemberUser(membership, *upd.AssigneeUserID) {
				return store.ErrNotFound
			}
			if err := s.store.Runs.AssignItemToUser(ctx, itemID, *upd.AssigneeUserID); err != nil {
				return runClosedAsConflict(err)
			}
		} else {
			if !isProjectMemberTeam(membership, *upd.AssigneeTeamID) {
				return store.ErrNotFound
			}
			if err := s.store.Runs.AssignItemToTeam(ctx, itemID, *upd.AssigneeTeamID); err != nil {
				return runClosedAsConflict(err)
			}
		}
	}
	s.audit(ctx, "update", "run_item", itemID)
	return nil
}

// SetRunItemJiraLink sets or clears a run item's Jira issue key
// (add-jira-connector). Rejected as a 409 once the parent run is closed,
// consistent with every other mutating run-item operation.
func (s *Service) SetRunItemJiraLink(ctx context.Context, itemID string, jiraIssueKey *string) (domain.RunItem, error) {
	it, err := s.store.Runs.SetItemJiraLink(ctx, itemID, jiraIssueKey)
	if err != nil {
		return domain.RunItem{}, runClosedAsConflict(err)
	}
	s.audit(ctx, "jira_link", "run_item", itemID)
	return it, nil
}

// SetRunItemJiraSync writes the Jira connector's cached issue summary/status
// for a run item (add-jira-connector).
func (s *Service) SetRunItemJiraSync(ctx context.Context, itemID, summary, status string) (domain.RunItem, error) {
	it, err := s.store.Runs.SetItemJiraSync(ctx, itemID, summary, status, time.Now())
	if err != nil {
		return domain.RunItem{}, jiraSyncWithoutLinkAsConflict(err)
	}
	return it, nil
}

func (s *Service) RunSummary(ctx context.Context, runID string) (domain.RunSummary, error) {
	return s.store.Runs.Summary(ctx, runID)
}

// comparisonSummary is summaryPoint plus a run's total duration
// (add-run-comparison-timing design.md D1) — comparison-only, so it stays
// separate from SuiteTrendPoint, which the unrelated Stability trend also
// uses and has no need for a duration figure.
func (s *Service) comparisonSummary(ctx context.Context, run domain.Run, items []domain.RunItem) (domain.RunComparisonSummary, error) {
	point := summaryPoint(run, items)
	durationMs, err := s.store.Runs.TotalDuration(ctx, run.ID)
	if err != nil {
		return domain.RunComparisonSummary{}, err
	}
	return domain.RunComparisonSummary{
		RunKey: point.RunKey, RunName: point.RunName, CreatedAt: point.CreatedAt,
		Total: point.Total, Counts: point.Counts, TotalDurationMs: durationMs,
	}, nil
}

// CompareRuns returns the categorized item-level diff between two closed
// runs from the same project, joined by case key (add-run-comparison-view).
// Older/newer is resolved by each run's CreatedAt, independent of which run
// ID is supplied first.
func (s *Service) CompareRuns(ctx context.Context, runID, otherRunID string) (domain.RunComparison, error) {
	runA, err := s.store.Runs.Get(ctx, runID)
	if err != nil {
		return domain.RunComparison{}, err
	}
	runB, err := s.store.Runs.Get(ctx, otherRunID)
	if err != nil {
		return domain.RunComparison{}, err
	}
	if runA.ProjectID != runB.ProjectID {
		return domain.RunComparison{}, invalid("both runs must belong to the same project")
	}
	if runA.Status != domain.RunStatusClosed || runB.Status != domain.RunStatusClosed {
		return domain.RunComparison{}, invalid("both runs must be closed")
	}

	older, newer := runA, runB
	if newer.CreatedAt.Before(older.CreatedAt) {
		older, newer = newer, older
	}

	olderItems, err := s.store.Runs.Items(ctx, older.ID, "")
	if err != nil {
		return domain.RunComparison{}, err
	}
	newerItems, err := s.store.Runs.Items(ctx, newer.ID, "")
	if err != nil {
		return domain.RunComparison{}, err
	}

	olderByCase := make(map[string]domain.RunItem, len(olderItems))
	for _, it := range olderItems {
		olderByCase[it.CaseKey] = it
	}
	newerByCase := make(map[string]domain.RunItem, len(newerItems))
	for _, it := range newerItems {
		newerByCase[it.CaseKey] = it
	}

	olderSummary, err := s.comparisonSummary(ctx, older, olderItems)
	if err != nil {
		return domain.RunComparison{}, err
	}
	newerSummary, err := s.comparisonSummary(ctx, newer, newerItems)
	if err != nil {
		return domain.RunComparison{}, err
	}

	cmp := domain.RunComparison{
		OlderRun: olderSummary,
		NewerRun: newerSummary,
		// Initialized non-nil so an empty category marshals as `[]`, matching
		// the openapi schema's non-nullable array — a nil slice would
		// otherwise encode as JSON `null` and break a client that assumes
		// an array (e.g. calling `.length` on the response field).
		Regressed: []domain.RunComparisonItem{},
		Improved:  []domain.RunComparisonItem{},
		Unchanged: []domain.RunComparisonItem{},
		Added:     []domain.RunComparisonItem{},
		Removed:   []domain.RunComparisonItem{},
	}

	for caseKey, oldItem := range olderByCase {
		newItem, stillPresent := newerByCase[caseKey]
		if !stillPresent {
			os := oldItem.CurrentStatus
			cmp.Removed = append(cmp.Removed, domain.RunComparisonItem{
				CaseKey: caseKey, CaseTitle: oldItem.Content.Title, StatusOlder: &os,
			})
			continue
		}
		os, ns := oldItem.CurrentStatus, newItem.CurrentStatus
		item := domain.RunComparisonItem{CaseKey: caseKey, CaseTitle: newItem.Content.Title, StatusOlder: &os, StatusNewer: &ns}
		switch {
		case os == domain.StatusPass && isBadVerdictStatus(ns):
			cmp.Regressed = append(cmp.Regressed, item)
		case isBadVerdictStatus(os) && ns == domain.StatusPass:
			cmp.Improved = append(cmp.Improved, item)
		default:
			cmp.Unchanged = append(cmp.Unchanged, item)
		}
	}
	for caseKey, newItem := range newerByCase {
		if _, existedBefore := olderByCase[caseKey]; existedBefore {
			continue
		}
		ns := newItem.CurrentStatus
		cmp.Added = append(cmp.Added, domain.RunComparisonItem{
			CaseKey: caseKey, CaseTitle: newItem.Content.Title, StatusNewer: &ns,
		})
	}

	return cmp, nil
}

func isProjectMemberUser(m domain.ProjectMembership, userID string) bool {
	for _, u := range m.Users {
		if u.UserID == userID {
			return true
		}
	}
	return false
}

func isProjectMemberTeam(m domain.ProjectMembership, teamID string) bool {
	for _, t := range m.Teams {
		if t.TeamID == teamID {
			return true
		}
	}
	return false
}

func summaryPoint(run domain.Run, items []domain.RunItem) domain.SuiteTrendPoint {
	point := domain.SuiteTrendPoint{
		RunKey: run.Key, RunName: run.Name, CreatedAt: run.CreatedAt,
		Counts: map[domain.Status]int{},
	}
	for _, it := range items {
		point.Counts[it.CurrentStatus]++
		point.Total++
	}
	return point
}

func isBadVerdictStatus(st domain.Status) bool {
	return st == domain.StatusFailed || st == domain.StatusBlocked
}
