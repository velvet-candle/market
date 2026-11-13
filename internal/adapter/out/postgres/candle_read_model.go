package postgres

import (
	"context"

	"top1logic/market/internal/adapter/out/postgres/convert"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/app/view"
)

var _ port.CandleReadModel = (*Store)(nil)

func (s *Store) ListCandles(ctx context.Context, f port.CandleFilter) ([]view.Candle, error) {
	rows, err := s.q.ListCandles(ctx, convert.FromCandleFilter(f))
	if err != nil {
		return nil, err
	}
	return convert.ToCandleViews(rows), nil
}

func (s *Store) ListSeries(ctx context.Context, f port.SeriesFilter) ([]view.Series, error) {
	rows, err := s.q.ListSeries(ctx, convert.FromSeriesFilter(f))
	if err != nil {
		return nil, err
	}
	return convert.ToSeriesViews(rows), nil
}
