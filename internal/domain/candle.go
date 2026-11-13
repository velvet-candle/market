package domain

import (
	"fmt"
	"time"
)

// Candle là một nến OHLCV. Khoá: (Symbol, Timeframe, Time).
// TODO(chốt sau): float64 cho giá là đủ để học; tiền thật nên dùng decimal.
type Candle struct {
	Symbol    Symbol
	Timeframe Timeframe
	Time      time.Time // thời điểm mở nến, UTC
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
}

// NewCandle kiểm luật OHLC: high là cao nhất, low là thấp nhất, không âm.
func NewCandle(sym Symbol, tf Timeframe, t time.Time, o, h, l, c, v float64) (Candle, error) {
	switch {
	case t.IsZero():
		return Candle{}, fmt.Errorf("%w: candle time is zero", ErrInvalidInput)
	case l <= 0 || o <= 0 || c <= 0:
		return Candle{}, fmt.Errorf("%w: %s %s non-positive price", ErrInvalidInput, sym, t.Format(time.DateOnly))
	case h < max(o, c) || l > min(o, c) || h < l:
		return Candle{}, fmt.Errorf("%w: %s %s OHLC out of order o=%v h=%v l=%v c=%v", ErrInvalidInput, sym, t.Format(time.DateOnly), o, h, l, c)
	case v < 0:
		return Candle{}, fmt.Errorf("%w: %s negative volume", ErrInvalidInput, sym)
	}
	return Candle{Symbol: sym, Timeframe: tf, Time: t.UTC(), Open: o, High: h, Low: l, Close: c, Volume: v}, nil
}
