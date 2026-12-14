package store

import (
	"context"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepo struct {
	pool *pgxpool.Pool
}

// Append records one write. actor_name is denormalized at write time so
// history remains readable even after the actor is deleted (design D5).
// entry.Detail is optional structured before/after state (add-version-restore
// design.md), stored as jsonb; nil is stored as SQL NULL, not "null".
func (r *AuditRepo) Append(ctx context.Context, entry domain.AuditEntry) error {
	var detail any
	if entry.Detail != nil {
		detail = entry.Detail
	}
	var projectID any
	if entry.ProjectID != "" {
		projectID = entry.ProjectID
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO audit_log (actor_kind, actor_id, actor_name, action, entity_type, entity_id, project_id, detail)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		entry.ActorKind, entry.ActorID, entry.ActorName, entry.Action, entry.EntityType, entry.EntityID, projectID, detail)
	return err
}

// ListByProject returns a project's most recent audit entries, newest
// first, capped to limit (project-activity-feed) — backs the dashboard
// Activity panel, using the project_id/occurred_at index the owning
// migration adds.
func (r *AuditRepo) ListByProject(ctx context.Context, projectID string, limit int) ([]domain.AuditEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, actor_kind, actor_id, actor_name, action, entity_type, entity_id, project_id, occurred_at, detail
		 FROM audit_log WHERE project_id = $1 ORDER BY occurred_at DESC LIMIT $2`,
		projectID, clampLimit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []domain.AuditEntry{}
	for rows.Next() {
		var e domain.AuditEntry
		var entryProjectID *string
		if err := rows.Scan(&e.ID, &e.ActorKind, &e.ActorID, &e.ActorName, &e.Action, &e.EntityType, &e.EntityID, &entryProjectID, &e.OccurredAt, &e.Detail); err != nil {
			return nil, err
		}
		if entryProjectID != nil {
			e.ProjectID = *entryProjectID
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachEntityNames(ctx, entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// entityNameQueries maps an audit entry's entity_type to a query selecting
// (id, name) for a set of that type's entities — project-activity-feed
// (#232): the activity feed had nothing but a raw UUID to show for an
// entry's entity. run_item has no name of its own; it resolves to its
// pinned case's key instead, matching how a run item is identified
// everywhere else in the UI.
//
// audit_log.entity_id is a plain text column, not uuid — comparisons cast
// the entity table's id to text rather than relying on pgx/Postgres to
// infer a uuid[] parameter type, so a malformed or non-UUID id (synthetic
// test fixtures, or any future non-UUID-keyed entity type) never errors the
// whole query; it just matches nothing.
var entityNameQueries = map[string]string{
	"project":    `SELECT id::text, key FROM projects WHERE id::text = ANY($1)`,
	"case":       `SELECT id::text, key FROM test_cases WHERE id::text = ANY($1)`,
	"suite":      `SELECT id::text, key FROM test_suites WHERE id::text = ANY($1)`,
	"run":        `SELECT id::text, key FROM test_runs WHERE id::text = ANY($1)`,
	"release":    `SELECT id::text, key FROM releases WHERE id::text = ANY($1)`,
	"test_plan":  `SELECT id::text, key FROM test_plans WHERE id::text = ANY($1)`,
	"folder":     `SELECT id::text, name FROM test_case_folders WHERE id::text = ANY($1)`,
	"attachment": `SELECT id::text, filename FROM result_attachments WHERE id::text = ANY($1)`,
	"run_item":   `SELECT i.id::text, c.key FROM test_run_items i JOIN test_cases c ON c.id = i.case_id WHERE i.id::text = ANY($1)`,
}

// attachEntityNames resolves each entry's EntityName with one bounded query
// per distinct entity type present in entries — at most len(entityNameQueries)
// queries, never proportional to the total audit log size. A read-time join
// rather than denormalizing at write time (like ActorName), so it also
// resolves entries already written before this existed, not just future
// ones. An entity that's since been deleted, or a type with no name/key to
// resolve (user, team, role, instance_settings, api_token), simply leaves
// EntityName empty — the UI falls back to the raw id, same as before.
func (r *AuditRepo) attachEntityNames(ctx context.Context, entries []domain.AuditEntry) error {
	idsByType := map[string][]string{}
	for _, e := range entries {
		idsByType[e.EntityType] = append(idsByType[e.EntityType], e.EntityID)
	}
	names := map[string]string{}
	for entityType, ids := range idsByType {
		query, ok := entityNameQueries[entityType]
		if !ok {
			continue
		}
		rows, err := r.pool.Query(ctx, query, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, name string
			if err := rows.Scan(&id, &name); err != nil {
				rows.Close()
				return err
			}
			names[id] = name
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
	}
	for i := range entries {
		entries[i].EntityName = names[entries[i].EntityID]
	}
	return nil
}

func (r *AuditRepo) ListByEntity(ctx context.Context, entityType, entityID string) ([]domain.AuditEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, actor_kind, actor_id, actor_name, action, entity_type, entity_id, project_id, occurred_at, detail
		 FROM audit_log WHERE entity_type = $1 AND entity_id = $2 ORDER BY occurred_at`,
		entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []domain.AuditEntry{}
	for rows.Next() {
		var e domain.AuditEntry
		var projectID *string
		if err := rows.Scan(&e.ID, &e.ActorKind, &e.ActorID, &e.ActorName, &e.Action, &e.EntityType, &e.EntityID, &projectID, &e.OccurredAt, &e.Detail); err != nil {
			return nil, err
		}
		if projectID != nil {
			e.ProjectID = *projectID
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
