// Package service implements the application use cases over the store.
// REST handlers (and later the MCP server) are thin adapters over this
// package. Validation happens here, before any storage access.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
	"github.com/Barayo/TestPulse/apps/api/internal/mailer"
	"github.com/Barayo/TestPulse/apps/api/internal/store"
)

// ValidationError marks input the caller can fix (HTTP 400).
type ValidationError struct{ msg string }

func (e *ValidationError) Error() string { return e.msg }

func invalid(format string, args ...any) error {
	return &ValidationError{msg: fmt.Sprintf(format, args...)}
}

// UnauthorizedError marks a failed or missing authentication (HTTP 401).
type UnauthorizedError struct{ msg string }

func (e *UnauthorizedError) Error() string { return e.msg }

func unauthorized(msg string) error { return &UnauthorizedError{msg: msg} }

// ForbiddenError marks an authenticated actor lacking permission for the
// requested action (HTTP 403).
type ForbiddenError struct{ msg string }

func (e *ForbiddenError) Error() string { return e.msg }

func forbidden(msg string) error { return &ForbiddenError{msg: msg} }

// ConflictError marks a request that's individually well-formed but
// conflicts with the resource's current state (HTTP 409) — e.g. mutating a
// closed run (add-run-lifecycle-status).
type ConflictError struct{ msg string }

func (e *ConflictError) Error() string { return e.msg }

func conflict(msg string) error { return &ConflictError{msg: msg} }

type Service struct {
	store *store.Store

	// Password-reset email (add-forgot-password), wired via WithMailer.
	// Zero-value here means passwordResetEnabled is false — every call
	// site that doesn't need this feature gets the correct, safe default
	// (ForgotPassword silently no-ops) with no changes required.
	mailer               mailer.Sender
	publicURL            string
	passwordResetEnabled bool

	// encryptionKey (TESTPULSE_ENCRYPTION_KEY) encrypts the OIDC client
	// secret at rest (add-sso-oidc design.md D7) — wired via
	// WithEncryptionKey. Empty means unset; saving a client secret without
	// it configured is rejected (see UpdateInstanceSettings). Unlike
	// oidc_only/the admin-claim mapping (both DB-backed and read live, since
	// a Tenant Admin can change them without a restart), this genuinely is
	// deploy-time config — rotating it would orphan any already-encrypted
	// secret, so it's resolved once at construction like PublicURL.
	encryptionKey string

	// logger is used for operational (not audit) logging: webhook delivery
	// failures, background worker tick failures, audit-append failures.
	// Defaults to a discard sink so tests and any Service constructed
	// without WithLogger never panic on a nil logger (add-service-request-
	// logging).
	logger *slog.Logger
}

func New(s *store.Store) *Service {
	return &Service{store: s, logger: slog.New(slog.DiscardHandler)}
}

// WithMailer enables password-reset email delivery (add-forgot-password).
// publicURL builds the absolute reset link; enabled mirrors
// config.Config.PasswordResetEnabled(), resolved once at construction.
func (s *Service) WithMailer(sender mailer.Sender, publicURL string, enabled bool) *Service {
	s.mailer = sender
	s.publicURL = publicURL
	s.passwordResetEnabled = enabled
	return s
}

// WithEncryptionKey configures the key used to encrypt the OIDC client
// secret at rest (add-sso-oidc design.md D7).
func (s *Service) WithEncryptionKey(key string) *Service {
	s.encryptionKey = key
	return s
}

// WithLogger configures operational logging for webhook delivery,
// background worker, and audit failures (add-service-request-logging).
func (s *Service) WithLogger(l *slog.Logger) *Service {
	s.logger = l
	return s
}

// PasswordResetEnabled reports whether this Service can send password-reset
// email — surfaced on GET /api/v1/meta so the login page knows whether to
// render the "Forgot password?" link (design.md). SMTP configuration is a
// boot-time snapshot (s.passwordResetEnabled); SSO-only (add-sso-oidc) is
// DB-backed and read live, since a Tenant Admin can change it without a
// restart — either one being true disables self-service recovery.
func (s *Service) PasswordResetEnabled(ctx context.Context) (bool, error) {
	if !s.passwordResetEnabled {
		return false, nil
	}
	settings, err := s.store.InstanceSettings.Get(ctx)
	if err != nil {
		return false, err
	}
	return !settings.OIDCOnly, nil
}

// --- Projects ---

// ProjectInput carries the fields needed to create a project. Description
// is optional. There is no owner concept — access is entirely determined by
// project membership (add-project-rbac), assigned by a Tenant Admin after
// creation via /projects/{id}/members.
type ProjectInput struct {
	Name        string
	Description string
}

func (s *Service) CreateProject(ctx context.Context, in ProjectInput) (domain.Project, error) {
	if err := domain.ValidateProjectName(in.Name); err != nil {
		return domain.Project{}, invalid("%s", err)
	}
	p, err := s.store.Projects.Create(ctx, in.Name, in.Description)
	if err != nil {
		return domain.Project{}, err
	}
	s.audit(ctx, "create", "project", p.ID)
	return p, nil
}

func (s *Service) GetProject(ctx context.Context, id string) (domain.Project, error) {
	return s.store.Projects.Get(ctx, id)
}

// HasAnyProject reports whether the instance has at least one project,
// bypassing RBAC entirely — there is no authenticated actor at server
// startup, where this is used to gate the one-time Sample Project seed
// (add-sample-project), mirroring BootstrapAdmin's own emptiness check.
func (s *Service) HasAnyProject(ctx context.Context) (bool, error) {
	projects, err := s.store.Projects.List(ctx)
	if err != nil {
		return false, err
	}
	return len(projects) > 0, nil
}

// MarkSample flags a project as the automatically-seeded showroom project
// (add-sample-project).
func (s *Service) MarkSample(ctx context.Context, projectID string) error {
	return s.store.Projects.MarkSample(ctx, projectID)
}

// ListProjects returns every project for a Tenant Admin, or only the
// projects the caller has an effective role on otherwise (add-project-rbac
// design.md D6) — non-Tenant-Admins never saw an unfiltered list again
// after this change.
func (s *Service) ListProjects(ctx context.Context) ([]domain.Project, error) {
	actor, ok := domain.ActorFromContext(ctx)
	if !ok {
		return nil, unauthorized("authentication required")
	}
	// A scoped agent token is confined to its own project, never the
	// token creator's broader membership (#163) -- checked first, the
	// same as requirePermission and Service.Authorize already do for
	// project-scoped resources (middleware.go, project_rbac.go).
	if actor.ScopedProjectID != nil {
		p, err := s.GetProject(ctx, *actor.ScopedProjectID)
		if err != nil {
			return nil, err
		}
		return []domain.Project{p}, nil
	}
	if actor.IsTenantAdmin {
		return s.store.Projects.List(ctx)
	}
	return s.store.Projects.ListForMember(ctx, actor.EffectiveUserID)
}

// ProjectSummaries returns the current actor's view of every non-archived
// project, including which ones they've favorited (design D3), filtered to
// membership for non-Tenant-Admins (add-project-rbac design.md D6).
func (s *Service) ProjectSummaries(ctx context.Context) ([]domain.ProjectSummary, error) {
	actor, ok := domain.ActorFromContext(ctx)
	if !ok {
		return nil, unauthorized("authentication required")
	}
	summaries, err := s.store.Projects.Summaries(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	if actor.IsTenantAdmin {
		return summaries, nil
	}
	// Same scoped-token narrowing as ListProjects (#163): a scoped
	// token's membership set must never fall back to the token
	// creator's own, or it leaks every project the creator belongs to.
	var allowedIDs []string
	if actor.ScopedProjectID != nil {
		allowedIDs = []string{*actor.ScopedProjectID}
	} else {
		member, err := s.store.Projects.ListForMember(ctx, actor.EffectiveUserID)
		if err != nil {
			return nil, err
		}
		allowedIDs = make([]string, len(member))
		for i, p := range member {
			allowedIDs[i] = p.ID
		}
	}
	allowed := make(map[string]bool, len(allowedIDs))
	for _, id := range allowedIDs {
		allowed[id] = true
	}
	filtered := make([]domain.ProjectSummary, 0, len(summaries))
	for _, sum := range summaries {
		if allowed[sum.ProjectID] {
			filtered = append(filtered, sum)
		}
	}
	return filtered, nil
}

// GetDetails fetches the full record for entityType/key (the MCP
// get_details tool, add-mcp-server) — entityType is one of "case", "suite",
// "run", "project", "release", "testPlan", matching Search's EntityType
// values so a search result can be fetched in full with one follow-up call.
// A key that exists under a different entity type is indistinguishable from
// a nonexistent key (store.ErrNotFound) — each *ByKey lookup is inherently
// scoped to its own table, so this never leaks cross-type existence.
func (s *Service) GetDetails(ctx context.Context, entityType, key string) (any, error) {
	switch entityType {
	case "case":
		id, err := s.CaseIDByKey(ctx, key)
		if err != nil {
			return nil, err
		}
		return s.GetCase(ctx, id)
	case "suite":
		id, err := s.SuiteIDByKey(ctx, key)
		if err != nil {
			return nil, err
		}
		return s.GetSuite(ctx, id)
	case "run":
		id, err := s.RunIDByKey(ctx, key)
		if err != nil {
			return nil, err
		}
		return s.GetRun(ctx, id)
	case "project":
		id, err := s.ProjectIDByKey(ctx, key)
		if err != nil {
			return nil, err
		}
		return s.GetProject(ctx, id)
	case "release":
		id, err := s.ReleaseIDByKey(ctx, key)
		if err != nil {
			return nil, err
		}
		return s.GetRelease(ctx, id)
	case "testPlan":
		id, err := s.TestPlanIDByKey(ctx, key)
		if err != nil {
			return nil, err
		}
		return s.GetTestPlan(ctx, id)
	default:
		return nil, invalid("unknown entity_type %q", entityType)
	}
}

// Search performs cross-entity full-text search over cases, suites, runs,
// projects, releases, and test plans (the MCP `search` tool, add-mcp-server).
// projectIDs must already be resolved to the caller's accessible projects —
// this method does no permission resolution of its own, matching every
// other project-scoped service method's division of labor with its caller.
// Search is cursor-paginated (add-mcp-search-listprojects-pagination) —
// cursor/limit and the returned nextCursor are opaque strings passed
// straight through to the store layer, which owns the actual offset
// encoding (design.md D2); Service does no cursor handling of its own,
// matching AccessibleProjectsPage's identical division of labor. An empty
// query is a valid browse-mode request, not a validation error
// (add-mcp-search-browse-mode design.md D3) — the store layer owns the
// mode switch entirely, so this method is a pure passthrough of query,
// entityType, cursor, and limit.
func (s *Service) Search(ctx context.Context, query string, projectIDs []string, entityType, cursor string, limit int) ([]domain.SearchResult, string, error) {
	if len(projectIDs) == 0 {
		return []domain.SearchResult{}, "", nil
	}
	return s.store.Search.Search(ctx, query, projectIDs, entityType, cursor, limit)
}

// ProjectUpdate carries optional changes; nil fields are left untouched.
type ProjectUpdate struct {
	Name         *string
	Description  *string
	Archived     *bool
	PublicAccess *bool
	// AutoArchiveExempt exempts the project from the instance-wide
	// auto-archive-inactive-projects policy (design.md D9 of
	// add-data-retention) — settable only by a Tenant Admin, checked in
	// UpdateProject itself, since this field needs a stricter gate than
	// the route's own manageProject permission floor.
	AutoArchiveExempt *bool
	// AssigneeRestrictedRecording (restrict-run-item-status-to-assignee)
	// gates recording results/status changes to an item's assignee. Same
	// manageProject floor as PublicAccess — no stricter gate needed.
	AssigneeRestrictedRecording *bool
	// LandingView sets this project's own landing-view override
	// (add-configurable-project-landing design.md D5) — same manageProject
	// floor as PublicAccess, not Tenant-Admin-only like AutoArchiveExempt.
	// ClearLandingView, when true, reverts it to inheriting the
	// instance-wide default (design.md's addendum: a dedicated action
	// rather than a null sentinel, mirroring DisableOIDC).
	LandingView      *string
	ClearLandingView *bool
}

func (s *Service) UpdateProject(ctx context.Context, id string, upd ProjectUpdate) (domain.Project, error) {
	if upd.Name == nil && upd.Description == nil && upd.Archived == nil && upd.PublicAccess == nil && upd.AutoArchiveExempt == nil &&
		upd.AssigneeRestrictedRecording == nil && upd.LandingView == nil && upd.ClearLandingView == nil {
		return domain.Project{}, invalid("nothing to update: provide name, description, archived, publicAccess, autoArchiveExempt, assigneeRestrictedRecording, landingView, and/or clearLandingView")
	}
	// enforce-archived-project-readonly Decision 6: the only permitted
	// write on an archived project is unarchiving it, alone — bundling any
	// other field change into the same request has no clean answer for
	// which change would apply first, so it's rejected outright rather
	// than defining an ordering.
	current, err := s.store.Projects.Get(ctx, id)
	if err != nil {
		return domain.Project{}, err
	}
	if current.Archived {
		unarchiving := upd.Archived != nil && !*upd.Archived
		onlyUnarchiving := unarchiving && upd.Name == nil && upd.Description == nil &&
			upd.PublicAccess == nil && upd.AutoArchiveExempt == nil &&
			upd.AssigneeRestrictedRecording == nil && upd.LandingView == nil && upd.ClearLandingView == nil
		if !onlyUnarchiving {
			return domain.Project{}, conflict("project is archived; unarchive it before making other changes")
		}
	}
	if upd.LandingView != nil && !validLandingViews[*upd.LandingView] {
		return domain.Project{}, invalid("landingView must be one of dashboard, library, suites, runs, reports")
	}
	if upd.AutoArchiveExempt != nil {
		actor, ok := domain.ActorFromContext(ctx)
		if !ok || !actor.IsTenantAdmin {
			return domain.Project{}, forbidden("only a Tenant Admin can set a project's auto-archive exemption")
		}
	}
	if upd.Name != nil {
		if err := domain.ValidateProjectName(*upd.Name); err != nil {
			return domain.Project{}, invalid("%s", err)
		}
		if err := s.store.Projects.Rename(ctx, id, *upd.Name); err != nil {
			return domain.Project{}, err
		}
		s.audit(ctx, "rename", "project", id)
	}
	if upd.Description != nil {
		if err := s.store.Projects.SetDescription(ctx, id, *upd.Description); err != nil {
			return domain.Project{}, err
		}
		s.audit(ctx, "update_description", "project", id)
	}
	if upd.Archived != nil {
		if *upd.Archived {
			if err := s.store.Projects.Archive(ctx, id); err != nil {
				return domain.Project{}, err
			}
			s.audit(ctx, "archive", "project", id)
		} else {
			// add-data-retention design.md D7: archiving must be
			// genuinely reversible — the archive-then-delete flow it
			// gates assumes so, and before this the flag was a
			// silent no-op when unset.
			if err := s.store.Projects.Unarchive(ctx, id); err != nil {
				return domain.Project{}, err
			}
			s.audit(ctx, "unarchive", "project", id)
		}
	}
	if upd.PublicAccess != nil {
		if err := s.store.Projects.SetPublicAccess(ctx, id, *upd.PublicAccess); err != nil {
			return domain.Project{}, err
		}
		s.audit(ctx, "update_public_access", "project", id)
	}
	if upd.AutoArchiveExempt != nil {
		if err := s.store.Projects.SetAutoArchiveExempt(ctx, id, *upd.AutoArchiveExempt); err != nil {
			return domain.Project{}, err
		}
		if *upd.AutoArchiveExempt {
			s.audit(ctx, "exempt_from_auto_archive", "project", id)
		} else {
			s.audit(ctx, "unexempt_from_auto_archive", "project", id)
		}
	}
	if upd.AssigneeRestrictedRecording != nil {
		if err := s.store.Projects.SetAssigneeRestrictedRecording(ctx, id, *upd.AssigneeRestrictedRecording); err != nil {
			return domain.Project{}, err
		}
		s.audit(ctx, "update_assignee_restricted_recording", "project", id)
	}
	if upd.ClearLandingView != nil && *upd.ClearLandingView {
		if err := s.store.Projects.SetLandingView(ctx, id, nil); err != nil {
			return domain.Project{}, err
		}
		s.audit(ctx, "clear_landing_view", "project", id)
	} else if upd.LandingView != nil {
		if err := s.store.Projects.SetLandingView(ctx, id, upd.LandingView); err != nil {
			return domain.Project{}, err
		}
		s.audit(ctx, "update_landing_view", "project", id)
	}
	return s.store.Projects.Get(ctx, id)
}

// DeleteProject queues an already-archived project for permanent
// background deletion (add-data-retention design.md D4/D6). The archived
// precondition is enforced here, server-side — never trusting the UI
// alone for anything destructive, this codebase's consistent pattern.
func (s *Service) DeleteProject(ctx context.Context, projectID string) error {
	p, err := s.store.Projects.Get(ctx, projectID)
	if err != nil {
		return err
	}
	if !p.Archived {
		return invalid("project must be archived before it can be deleted")
	}
	if err := s.store.Projects.MarkForDeletion(ctx, projectID); err != nil {
		return err
	}
	s.audit(ctx, "delete", "project", projectID)
	return nil
}

// StarProject and UnstarProject are only available to human users (design
// D2/project-favorites) — an agent actor's ID is its API token's id, not a
// row in users, so favoriting as an agent has no meaningful target.
func (s *Service) StarProject(ctx context.Context, projectID string) error {
	actor, err := s.userActor(ctx)
	if err != nil {
		return err
	}
	if _, err := s.store.Projects.Get(ctx, projectID); err != nil {
		return err
	}
	if err := s.store.Projects.Star(ctx, actor.ID, projectID); err != nil {
		return err
	}
	s.audit(ctx, "star", "project", projectID)
	return nil
}

func (s *Service) UnstarProject(ctx context.Context, projectID string) error {
	actor, err := s.userActor(ctx)
	if err != nil {
		return err
	}
	if err := s.store.Projects.Unstar(ctx, actor.ID, projectID); err != nil {
		return err
	}
	s.audit(ctx, "unstar", "project", projectID)
	return nil
}

// AssignProjectTag and RemoveProjectTag manage a project's tags
// (add-project-tags) — shared project state, not per-user like favorites,
// so unlike StarProject/UnstarProject these are open to any actor (human
// or agent) the router's read-permission middleware already let through.
func (s *Service) AssignProjectTag(ctx context.Context, projectID, tagName string) error {
	if err := s.store.Tags.Assign(ctx, projectID, tagName); err != nil {
		return err
	}
	s.audit(ctx, "tag", "project", projectID)
	return nil
}

func (s *Service) RemoveProjectTag(ctx context.Context, projectID, tagName string) error {
	if err := s.store.Tags.Remove(ctx, projectID, tagName); err != nil {
		return err
	}
	s.audit(ctx, "untag", "project", projectID)
	return nil
}

// ListTagNames returns the full shared tag vocabulary, for the project
// list's filter control and the tag picker's autocomplete options.
func (s *Service) ListTagNames(ctx context.Context) ([]string, error) {
	return s.store.Tags.ListNames(ctx)
}

func (s *Service) userActor(ctx context.Context) (domain.Actor, error) {
	actor, ok := domain.ActorFromContext(ctx)
	if !ok {
		return domain.Actor{}, unauthorized("authentication required")
	}
	if actor.Kind != domain.ActorKindUser {
		return domain.Actor{}, invalid("favorites are only available to user accounts, not agents")
	}
	return actor, nil
}

// --- Cases ---

// jiraSyncWithoutLinkAsConflict translates the store's "no link set"
// sentinel into the service's 409 ConflictError (add-jira-connector),
// mirroring runClosedAsConflict.
func jiraSyncWithoutLinkAsConflict(err error) error {
	if errors.Is(err, store.ErrJiraLinkNotSet) {
		return conflict("jira issue key is not set")
	}
	return err
}

// MaxRecentCaseExecutionsLimit bounds the `limit` param on
// RecentCaseExecutions so it can never become an unbounded-fetch escape
// hatch (add-case-result-history).
const MaxRecentCaseExecutionsLimit = 50

// --- Folders ---

// FolderDeletePreview previews how many cases and descendant folders a
// delete of folderID would remove, for the confirmation dialog to show
// before the user confirms (add-delete-mode).
type FolderDeletePreview struct {
	CaseCount   int `json:"caseCount"`
	FolderCount int `json:"folderCount"`
}

// --- Suites ---

// --- Releases & Test Plans ---
//
// Release/Test Plan CRUD carries no actor/permission parameter, matching
// CreateSuite/CreateRun's shape: like every other project-scoped resource,
// authorization (manageProject) is enforced by requirePermission at the
// routing layer, not here (see CloseRun's comment for the established
// precedent this follows).

// --- Requirements (add-requirements-traceability) ---
//
// Requirement CRUD carries no actor/permission parameter, matching
// Release/TestPlan CRUD's shape above — manageProject is enforced by
// requirePermission at the routing layer.

// --- Runs ---

// RunInput creates a run from a suite's cases and/or an explicit list,
// optionally scoped to a Test Plan (introduce-release-test-plan).
type RunInput struct {
	Name       string
	SuiteID    string
	TestPlanID string
	CaseIDs    []string
	// Configuration is an optional free-text execution-configuration
	// label (add-run-configurations, #129) — same spirit as a case's
	// free-text platform/tags, not a managed/enumerated value.
	Configuration string
}

// runClosedAsConflict translates the store's closed-run sentinel into the
// service's 409 ConflictError, leaving every other error (including
// ErrNotFound) unchanged.
func runClosedAsConflict(err error) error {
	if errors.Is(err, store.ErrRunClosed) {
		return conflict("run is closed")
	}
	return err
}

// ItemUpdate carries optional status and/or assignee changes. AssigneeUserID
// and AssigneeTeamID are mutually exclusive (link-run-item-assignee-to-identity).
type ItemUpdate struct {
	Status         *string
	AssigneeUserID *string
	AssigneeTeamID *string
}
