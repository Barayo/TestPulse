package service

import (
	"context"
	"errors"
	"time"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
	"github.com/Barayo/TestPulse/apps/api/internal/store"
)

// CreateCase creates a case; an empty folderID defaults to the project's
// root folder (design D8).
// resolveStepGroupRefs expands every GroupRef-carrying step entry into its
// referenced step group's full step sequence — every resulting step is
// stamped with the same GroupRef (GroupID/GroupKey plus a
// SnapshotUpdatedAt), so a contiguous run of resolved steps sharing one
// GroupRef is how a client identifies "one group block" after save
// (add-reusable-steps design.md: snapshot at save time, never a live
// reference). The server looks up each referenced group itself and
// discards any client-supplied Action/Expected on a GroupRef entry — a
// client's claim about a group's content is never trusted, closing the
// spoofing gap a naive client-snapshot design would open. A GroupRef to a
// group outside projectID, or to no group at all, is rejected.
//
// previousSteps is the case's own previous version's already-resolved
// step content — nil for CreateCase (no previous version exists). It
// exists to fix a real bug found during frontend design (Pepe, reviewing
// this exact function): without it, editing a case for any reason
// silently re-resolved every GroupRef entry to its group's *current*
// content, even one the author never chose to refresh — directly
// contradicting spec.md's "staleness is surfaced, never applied
// silently." Now: an incoming entry's SnapshotUpdatedAt is compared
// against the group's actual current UpdatedAt. A match (the client just
// refreshed, or created the reference fresh) resolves to current content.
// A mismatch means the client is knowingly resending an old, unrefreshed
// snapshot — the server looks up that exact (group, snapshot) pair in
// previousSteps and carries its content forward unchanged instead of
// silently adopting the group's new content. That carried-forward content
// was itself server-resolved and persisted by this same service on a
// prior save, never client-supplied, so reusing it verbatim carries no
// spoofing risk. If no match is found there (e.g. a brand-new reference
// just inserted in this edit), it falls back to resolving fresh — the
// same safe default CreateCase always uses.
//
// A contiguous run of input steps sharing one GroupRef.GroupKey is
// resolved exactly ONCE, not once per entry in the run. Found via a real
// e2e test, not code review: the frontend (matching what the server
// itself produces) represents an already-resolved reference as N flat
// steps that all carry the same GroupRef — resolving each independently
// would re-expand the group N times, producing N*len(group.Steps) steps
// instead of len(group.Steps) on every save that merely round-trips an
// untouched block (e.g. editing an unrelated field elsewhere in the
// case).
func (s *Service) resolveStepGroupRefs(ctx context.Context, projectID string, steps, previousSteps []domain.Step) ([]domain.Step, error) {
	resolved := make([]domain.Step, 0, len(steps))
	for i := 0; i < len(steps); {
		step := steps[i]
		if step.GroupRef == nil {
			resolved = append(resolved, step)
			i++
			continue
		}
		j := i + 1
		for j < len(steps) && steps[j].GroupRef != nil && steps[j].GroupRef.GroupKey == step.GroupRef.GroupKey {
			j++
		}
		i = j

		group, err := s.store.StepGroups.GetByKey(ctx, step.GroupRef.GroupKey)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
		// One generic message for both "no such group" and "group exists
		// but belongs to another project" (matches
		// validateCustomFieldValuesAgainst's precedent) — a distinguishable
		// error would let an actor probe whether a specific step-group key
		// exists in a project they can't otherwise see into.
		if err != nil || group.ProjectID != projectID {
			return nil, invalid("step group %q not found", step.GroupRef.GroupKey)
		}

		if !step.GroupRef.SnapshotUpdatedAt.Equal(group.UpdatedAt) {
			if carried, ok := carryForwardGroupRef(previousSteps, group.ID, step.GroupRef.SnapshotUpdatedAt); ok {
				resolved = append(resolved, carried...)
				continue
			}
		}

		for _, groupStep := range group.Steps {
			resolved = append(resolved, domain.Step{
				Action:   groupStep.Action,
				Expected: groupStep.Expected,
				GroupRef: &domain.StepGroupRef{GroupID: group.ID, GroupKey: group.Key, SnapshotUpdatedAt: group.UpdatedAt},
			})
		}
	}
	return resolved, nil
}

// checkFolderBelongsToProject confines folderID to projectID before any
// create/insert that would otherwise trust a caller-supplied folder ID
// verbatim (Luis's post-implementation review of add-folder-slug-urls,
// 2026-09-10) -- the same cross-project graft risk #175 already fixed for
// MoveCase/MoveFolder, but CreateCase/CreateFolder/BulkAddCases never had
// the equivalent check. An empty folderID is left alone: it resolves to the
// caller's own project's root folder downstream (store.resolveFolderID),
// which is always correct.
func (s *Service) checkFolderBelongsToProject(ctx context.Context, projectID, folderID string) error {
	if folderID == "" {
		return nil
	}
	destProjectID, err := s.store.Folders.ProjectID(ctx, folderID)
	if err != nil {
		return err
	}
	if destProjectID != projectID {
		return invalid("folder belongs to a different project")
	}
	return nil
}

func (s *Service) CreateCase(ctx context.Context, projectID, folderID string, content domain.CaseContent) (domain.TestCase, error) {
	if err := content.Validate(); err != nil {
		return domain.TestCase{}, invalid("%s", err)
	}
	if err := s.checkFolderBelongsToProject(ctx, projectID, folderID); err != nil {
		return domain.TestCase{}, err
	}
	if err := s.validateCustomFieldValues(ctx, projectID, content.CustomFields); err != nil {
		return domain.TestCase{}, err
	}
	resolvedSteps, err := s.resolveStepGroupRefs(ctx, projectID, content.Steps, nil)
	if err != nil {
		return domain.TestCase{}, err
	}
	content.Steps = resolvedSteps
	actorKind, actorRefID := resolveActor(ctx)
	c, err := s.store.Cases.Create(ctx, projectID, folderID, content, actorKind, actorRefID)
	if err != nil {
		return domain.TestCase{}, err
	}
	s.audit(ctx, "create", "case", c.ID)
	return c, nil
}

// BulkAddCases creates every content in contents as one atomic batch — the
// MCP bulk_add_cases tool's flagship use case (add-mcp-server design.md:
// "atomic, all-or-nothing"). An empty folderID defaults to the project's
// root folder, same as CreateCase. If any case fails validation, none are
// created; the error names the failing case's position so an agent can fix
// and retry without re-diagnosing the whole batch.
func (s *Service) BulkAddCases(ctx context.Context, projectID, folderID string, contents []domain.CaseContent) ([]domain.TestCase, error) {
	if len(contents) == 0 {
		return nil, invalid("cases is required")
	}
	if err := s.checkFolderBelongsToProject(ctx, projectID, folderID); err != nil {
		return nil, err
	}
	// Custom fields fetched once for the whole batch rather than once per
	// case (#180's lower-impact companion N+1) -- every case validates
	// against the same project's field list.
	fields, err := s.store.CustomFields.List(ctx, projectID)
	if err != nil {
		return nil, err
	}
	resolvedContents := make([]domain.CaseContent, len(contents))
	for i, content := range contents {
		if err := content.Validate(); err != nil {
			return nil, invalid("case %d: %s", i, err)
		}
		if err := validateCustomFieldValuesAgainst(fields, content.CustomFields); err != nil {
			return nil, err
		}
		// Security review finding: this batch path must resolve GroupRef
		// steps the same as CreateCase/EditCase — skipping it let an
		// unvalidated, potentially cross-project or nonexistent group
		// reference reach the store, breaking this tool's own
		// all-or-nothing contract.
		resolvedSteps, err := s.resolveStepGroupRefs(ctx, projectID, content.Steps, nil)
		if err != nil {
			return nil, err
		}
		content.Steps = resolvedSteps
		resolvedContents[i] = content
	}
	actorKind, actorRefID := resolveActor(ctx)
	cases, err := s.store.Cases.CreateBatch(ctx, projectID, folderID, resolvedContents, actorKind, actorRefID)
	if err != nil {
		return nil, err
	}
	for _, c := range cases {
		s.audit(ctx, "create", "case", c.ID)
	}
	return cases, nil
}

func (s *Service) MoveCase(ctx context.Context, caseID, folderID string) error {
	if folderID == "" {
		return invalid("folderId is required")
	}
	before, err := s.store.Cases.Get(ctx, caseID)
	if err != nil {
		return err
	}
	// The destination folder must belong to the same project as the case
	// (#175) -- otherwise a folder in another project can graft the case
	// into a subtree that project's own routine folder-delete will later
	// cascade into, destroying it with no permission check on this
	// project ever having run.
	destProjectID, err := s.store.Folders.ProjectID(ctx, folderID)
	if err != nil {
		return err
	}
	if destProjectID != before.ProjectID {
		return invalid("target folder belongs to a different project")
	}
	if err := s.store.Cases.Move(ctx, caseID, folderID); err != nil {
		return err
	}
	s.audit(ctx, "move", "case", caseID, map[string]any{"from": before.FolderID, "to": folderID})
	return nil
}

func (s *Service) EditCase(ctx context.Context, caseID string, content domain.CaseContent) (domain.TestCase, error) {
	if err := content.Validate(); err != nil {
		return domain.TestCase{}, invalid("%s", err)
	}
	projectID, err := s.store.Cases.ProjectID(ctx, caseID)
	if err != nil {
		return domain.TestCase{}, err
	}
	if len(content.CustomFields) > 0 {
		if err := s.validateCustomFieldValues(ctx, projectID, content.CustomFields); err != nil {
			return domain.TestCase{}, err
		}
	}
	var previousSteps []domain.Step
	if hasGroupRef(content.Steps) {
		previous, err := s.store.Cases.Get(ctx, caseID)
		if err != nil {
			return domain.TestCase{}, err
		}
		previousSteps = previous.Content.Steps
	}
	resolvedSteps, err := s.resolveStepGroupRefs(ctx, projectID, content.Steps, previousSteps)
	if err != nil {
		return domain.TestCase{}, err
	}
	content.Steps = resolvedSteps
	actorKind, actorRefID := resolveActor(ctx)
	c, err := s.store.Cases.NewVersion(ctx, caseID, content, actorKind, actorRefID)
	if err != nil {
		return domain.TestCase{}, err
	}
	s.audit(ctx, "edit", "case", caseID)
	return c, nil
}

// RestoreVersion reverts a case to an old version's content by creating a
// **new** version copied from it — it never rewinds `current_version` in
// place, so a version number is never reused for different content (see
// add-version-restore design.md: any run pinning that number via the
// (case_id, version) FK must keep pointing at the same content forever).
func (s *Service) RestoreVersion(ctx context.Context, caseID string, version int) (domain.TestCase, error) {
	versions, err := s.store.Cases.Versions(ctx, caseID)
	if err != nil {
		return domain.TestCase{}, err
	}
	var target *domain.CaseVersion
	for i := range versions {
		if versions[i].Version == version {
			target = &versions[i]
			break
		}
	}
	if target == nil {
		return domain.TestCase{}, store.ErrNotFound
	}
	actorKind, actorRefID := resolveActor(ctx)
	c, err := s.store.Cases.NewVersion(ctx, caseID, target.Content, actorKind, actorRefID)
	if err != nil {
		return domain.TestCase{}, err
	}
	s.audit(ctx, "restore", "case", caseID, map[string]any{"restoredFrom": version, "newVersion": c.CurrentVersion})
	return c, nil
}

// SetCaseJiraLink sets or clears (jiraIssueKey == nil) a case's Jira issue
// key, independent of its versioned content — never creates a new version.
func (s *Service) SetCaseJiraLink(ctx context.Context, caseID string, jiraIssueKey *string) (domain.TestCase, error) {
	c, err := s.store.Cases.SetJiraLink(ctx, caseID, jiraIssueKey)
	if err != nil {
		return domain.TestCase{}, err
	}
	s.audit(ctx, "jira_link", "case", caseID)
	return c, nil
}

// SetCaseJiraSync writes the Jira connector's cached issue summary/status
// for a case (add-jira-connector) — the connector's own write path, not
// reachable through the content-edit endpoint.
func (s *Service) SetCaseJiraSync(ctx context.Context, caseID, summary, status string) (domain.TestCase, error) {
	c, err := s.store.Cases.SetJiraSync(ctx, caseID, summary, status, time.Now())
	if err != nil {
		return domain.TestCase{}, jiraSyncWithoutLinkAsConflict(err)
	}
	return c, nil
}

func (s *Service) GetCase(ctx context.Context, caseID string) (domain.TestCase, error) {
	return s.store.Cases.Get(ctx, caseID)
}

func (s *Service) ListCases(ctx context.Context, projectID string) ([]domain.TestCase, error) {
	return s.store.Cases.List(ctx, projectID)
}

// ListCasesPage is ListCases, cursor-paginated (add-cursor-pagination) —
// backs GET /projects/{projectKey}/cases. ListCases itself is untouched.
func (s *Service) ListCasesPage(ctx context.Context, projectID, cursor string, limit int) ([]domain.TestCase, string, error) {
	return s.store.Cases.ListPage(ctx, projectID, cursor, limit)
}

// ListJiraLinkedCases returns a project's cases with a non-null
// jiraIssueKey (add-jira-connector) — the "jiraLinked=true" filter on the
// case-list endpoint, resolved as a DB-level query, not a client-side scan.
func (s *Service) ListJiraLinkedCases(ctx context.Context, projectID string) ([]domain.TestCase, error) {
	return s.store.Cases.ListJiraLinked(ctx, projectID)
}

func (s *Service) CaseVersions(ctx context.Context, caseID string) ([]domain.CaseVersion, error) {
	return s.store.Cases.Versions(ctx, caseID)
}

func (s *Service) CaseExecutions(ctx context.Context, caseID string) ([]domain.CaseExecution, error) {
	return s.store.Runs.ExecutionsByCase(ctx, caseID)
}

// RecentCaseExecutions is a thin passthrough to the store's bounded,
// recency-ordered query — no aggregation logic here, per design.md.
func (s *Service) RecentCaseExecutions(ctx context.Context, caseID string, limit int) ([]domain.CaseExecution, error) {
	if limit <= 0 || limit > MaxRecentCaseExecutionsLimit {
		return nil, invalid("limit must be between 1 and %d", MaxRecentCaseExecutionsLimit)
	}
	return s.store.Runs.ExecutionsByCaseRecent(ctx, caseID, limit)
}

func (s *Service) DeleteCase(ctx context.Context, caseID string) error {
	if err := s.store.Cases.SoftDelete(ctx, caseID); err != nil {
		return err
	}
	s.audit(ctx, "delete", "case", caseID)
	return nil
}

// resolveActor reads the authenticated caller's kind/ref off the request
// context, falling back to "unknown" when none is resolved (reachable only
// if a call site ran ahead of auth middleware).
func resolveActor(ctx context.Context) (domain.ResultActorKind, string) {
	if actor, ok := domain.ActorFromContext(ctx); ok {
		return domain.ResultActorKind(actor.Kind), actor.ID
	}
	return domain.ResultActorUnknown, ""
}

// hasGroupRef reports whether any step carries a GroupRef — EditCase only
// pays for fetching the case's previous version's content (needed by
// carryForwardGroupRef) when there's actually a group reference to
// resolve.
func hasGroupRef(steps []domain.Step) bool {
	for _, s := range steps {
		if s.GroupRef != nil {
			return true
		}
	}
	return false
}

// carryForwardGroupRef finds the contiguous run of steps in previousSteps
// stamped with GroupRef{GroupID: groupID, SnapshotUpdatedAt:
// snapshotUpdatedAt} and returns a copy of it, if present.
func carryForwardGroupRef(previousSteps []domain.Step, groupID string, snapshotUpdatedAt time.Time) ([]domain.Step, bool) {
	matches := func(s domain.Step) bool {
		return s.GroupRef != nil && s.GroupRef.GroupID == groupID && s.GroupRef.SnapshotUpdatedAt.Equal(snapshotUpdatedAt)
	}
	for i := 0; i < len(previousSteps); i++ {
		if !matches(previousSteps[i]) {
			continue
		}
		j := i
		for j < len(previousSteps) && matches(previousSteps[j]) {
			j++
		}
		run := make([]domain.Step, j-i)
		copy(run, previousSteps[i:j])
		return run, true
	}
	return nil, false
}
