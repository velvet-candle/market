-- +goose Up
ALTER TABLE ingest_runs ADD COLUMN mode text NOT NULL DEFAULT 'incremental'
    CHECK (mode IN ('backfill', 'full', 'incremental', 'manual'));
-- Các lượt cũ có khoảng dài hơn 30 ngày là backfill.
UPDATE ingest_runs SET mode = 'backfill' WHERE range_to - range_from > 30;
ALTER TABLE ingest_runs ALTER COLUMN mode DROP DEFAULT;
CREATE INDEX ingest_runs_mode_idx ON ingest_runs (symbol, timeframe, mode, finished_at DESC) WHERE status = 'ok';

-- +goose Down
DROP INDEX ingest_runs_mode_idx;
ALTER TABLE ingest_runs DROP COLUMN mode;
