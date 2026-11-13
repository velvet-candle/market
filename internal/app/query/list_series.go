package query

import (
	"context"
	"fmt"

	"top1logic/market/internal/app/port"
	"top1logic/market/internal/app/view"
	"top1logic/market/internal/domain"
)

const (
	DefaultSeriesLimit = 100
	MaxSeriesLimit     = 1000
	MaxSeriesSymbols   = 100
)

// ListSeries: các trường rỗng = không lọc.
type ListSeries struct {
	Symbols   []string
	Timeframe string
	Limit     int
	Offset    int
}

type ListSeriesHandler struct{ rm port.CandleReadModel }

func NewListSeriesHandler(rm port.CandleReadModel) ListSeriesHandler {
	return ListSeriesHandler{rm: rm}
}

func (h ListSeriesHandler) Handle(ctx context.Context, q ListSeries) ([]view.Series, error) {
	if len(q.Symbols) > MaxSeriesSymbols {
		return nil, fmt.Errorf("%w: at most %d symbols", domain.ErrInvalidInput, MaxSeriesSymbols)
	}
	f := port.SeriesFilter{Limit: q.Limit, Offset: q.Offset}
	for _, s := range q.Symbols {
		sym, err := domain.NewSymbol(s)
		if err != nil {
			return nil, err
		}
		f.Symbols = append(f.Symbols, sym)
	}
	if q.Timeframe != "" {
		tf, err := domain.NewTimeframe(q.Timeframe)
		if err != nil {
			return nil, err
		}
		f.Timeframe = &tf
	}
	switch {
	case f.Limit == 0:
		f.Limit = DefaultSeriesLimit
	case f.Limit < 0 || f.Limit > MaxSeriesLimit:
		return nil, fmt.Errorf("%w: limit must be 1..%d", domain.ErrInvalidInput, MaxSeriesLimit)
	}
	if f.Offset < 0 {
		return nil, fmt.Errorf("%w: offset must be >= 0", domain.ErrInvalidInput)
	}
	return h.rm.ListSeries(ctx, f)
}
