-- +goose Up
ALTER TABLE ingest_runs ADD COLUMN skipped integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE ingest_runs DROP COLUMN skipped;
