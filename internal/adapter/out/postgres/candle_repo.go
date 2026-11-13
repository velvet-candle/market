package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"top1logic/market/internal/adapter/out/postgres/convert"
	"top1logic/market/internal/adapter/out/postgres/sqlc"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/domain"
)

var _ port.CandleRepository = (*Store)(nil)

func (s *Store) UpsertCandles(ctx context.Context, source string, candles []domain.Candle) (int, error) {
	n, err := s.q.UpsertCandles(ctx, convert.FromCandles(source, candles))
	return int(n), err
}

func (s *Store) LatestCandleTime(ctx context.Context, sym domain.Symbol, tf domain.Timeframe) (time.Time, bool, error) {
	t, err := s.q.LatestCandleTime(ctx, sqlc.LatestCandleTimeParams{Symbol: sym.String(), Timeframe: tf.String()})
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return t.UTC(), true, nil
}
