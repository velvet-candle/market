-- name: ListCandles :many
-- N nến gần nhất trong [from, to], trả về tăng dần theo thời gian.
SELECT ts, open, high, low, close, volume
FROM (
    SELECT ts, open, high, low, close, volume
    FROM candles
    WHERE symbol = @symbol AND timeframe = @timeframe
      AND ts >= @from_ts AND ts <= @to_ts
    ORDER BY ts DESC
    LIMIT @lim
) latest
ORDER BY ts;

-- name: ListSeries :many
SELECT symbol, timeframe, count(*) AS count,
       min(ts)::timestamptz AS first, max(ts)::timestamptz AS last
FROM candles
WHERE (sqlc.narg(symbols)::text[] IS NULL OR symbol = ANY(sqlc.narg(symbols)::text[]))
  AND (sqlc.narg(timeframe)::text IS NULL OR timeframe = sqlc.narg(timeframe)::text)
GROUP BY symbol, timeframe
ORDER BY symbol, timeframe
LIMIT @lim OFFSET @off;

-- name: UpsertCandles :execrows
-- Ghi hàng loạt bằng mảng song song; trùng khoá thì ghi đè (chạy lại không sinh trùng).
INSERT INTO candles (symbol, timeframe, ts, open, high, low, close, volume, source, fetched_at)
SELECT unnest(@symbols::text[]), unnest(@timeframes::text[]), unnest(@ts::timestamptz[]),
       unnest(@opens::float8[]), unnest(@highs::float8[]), unnest(@lows::float8[]),
       unnest(@closes::float8[]), unnest(@volumes::float8[]),
       @source::text, now()
ON CONFLICT (symbol, timeframe, ts) DO UPDATE SET
    open = EXCLUDED.open, high = EXCLUDED.high, low = EXCLUDED.low, close = EXCLUDED.close,
    volume = EXCLUDED.volume, source = EXCLUDED.source, fetched_at = EXCLUDED.fetched_at;

-- name: LatestCandleTime :one
SELECT ts FROM candles
WHERE symbol = @symbol AND timeframe = @timeframe
ORDER BY ts DESC
LIMIT 1;
