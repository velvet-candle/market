-- name: InsertIngestRun :exec
INSERT INTO ingest_runs (source, symbol, timeframe, mode, range_from, range_to, started_at, finished_at, status, rows, skipped, error)
VALUES (@source, @symbol, @timeframe, @mode, @range_from, @range_to, @started_at, @finished_at, @status, @rows, @skipped, sqlc.narg(error));

-- name: LastSuccessfulRun :one
SELECT finished_at FROM ingest_runs
WHERE symbol = @symbol AND timeframe = @timeframe AND status = 'ok' AND mode = ANY(@modes::text[])
ORDER BY finished_at DESC
LIMIT 1;
