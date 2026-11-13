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
GROUP BY symbol, timeframe
ORDER BY symbol, timeframe;
