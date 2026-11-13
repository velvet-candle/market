package query

import (
	"context"
	"fmt"
	"time"

	"top1logic/market/internal/app/port"
	"top1logic/market/internal/app/view"
	"top1logic/market/internal/domain"
)

const (
	DefaultLimit = 300
	MaxLimit     = 5000
)

type GetCandles struct {
	Symbol    string
	Timeframe string
	From, To  *time.Time
	Limit     int
}

type GetCandlesResult struct {
	Symbol    domain.Symbol
	Timeframe domain.Timeframe
	Candles   []view.Candle
}

type GetCandlesHandler struct{ rm port.CandleReadModel }

func NewGetCandlesHandler(rm port.CandleReadModel) GetCandlesHandler {
	return GetCandlesHandler{rm: rm}
}

func (h GetCandlesHandler) Handle(ctx context.Context, q GetCandles) (GetCandlesResult, error) {
	sym, err := domain.NewSymbol(q.Symbol)
	if err != nil {
		return GetCandlesResult{}, err
	}
	tf, err := domain.NewTimeframe(q.Timeframe)
	if err != nil {
		return GetCandlesResult{}, err
	}
	f := port.CandleFilter{Symbol: sym, Timeframe: tf, From: time.Unix(0, 0).UTC(), To: time.Now().UTC(), Limit: q.Limit}
	if q.From != nil {
		f.From = *q.From
	}
	if q.To != nil {
		f.To = *q.To
	}
	if f.From.After(f.To) {
		return GetCandlesResult{}, fmt.Errorf("%w: from > to", domain.ErrInvalidInput)
	}
	switch {
	case f.Limit == 0:
		f.Limit = DefaultLimit
	case f.Limit < 0 || f.Limit > MaxLimit:
		return GetCandlesResult{}, fmt.Errorf("%w: limit must be 1..%d", domain.ErrInvalidInput, MaxLimit)
	}
	candles, err := h.rm.ListCandles(ctx, f)
	if err != nil {
		return GetCandlesResult{}, err
	}
	return GetCandlesResult{Symbol: sym, Timeframe: tf, Candles: candles}, nil
}
