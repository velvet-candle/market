// Package port: interface chiều ra mà app cần. Adapter out implement.
package port

import (
	"context"
	"time"

	"top1logic/market/internal/app/view"
	"top1logic/market/internal/domain"
)

type CandleFilter struct {
	Symbol    domain.Symbol
	Timeframe domain.Timeframe
	From, To  time.Time
	Limit     int // N nến gần nhất trong [From, To]
}

// SeriesFilter: rỗng = không lọc.
type SeriesFilter struct {
	Symbols   []domain.Symbol
	Timeframe *domain.Timeframe
	Limit     int
	Offset    int
}

// CandleReadModel: phía đọc (CQRS), trả thẳng view, không qua domain.
type CandleReadModel interface {
	ListCandles(ctx context.Context, f CandleFilter) ([]view.Candle, error)
	ListSeries(ctx context.Context, f SeriesFilter) ([]view.Series, error)
}
