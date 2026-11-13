-- name: InsertIngestRun :exec
INSERT INTO ingest_runs (source, symbol, timeframe, range_from, range_to, started_at, finished_at, status, rows, skipped, error)
VALUES (@source, @symbol, @timeframe, @range_from, @range_to, @started_at, @finished_at, @status, @rows, @skipped, sqlc.narg(error));
