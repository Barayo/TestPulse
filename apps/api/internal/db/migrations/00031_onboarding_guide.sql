-- +goose Up
-- add-onboarding-guide design.md D1: a nullable, server-set timestamp
-- marking when an account dismissed (skipped or completed) the first-run
-- onboarding modal. No backfill: every existing account defaults to NULL,
-- so every pre-existing account sees the modal once after this ships —
-- an accepted, intentional rollout choice (design.md Migration Plan #6),
-- not a gap.
ALTER TABLE users
    ADD COLUMN onboarding_dismissed_at timestamptz;

-- +goose Down
ALTER TABLE users
    DROP COLUMN onboarding_dismissed_at;
