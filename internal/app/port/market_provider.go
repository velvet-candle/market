package port

import (
	"context"
	"time"

	"top1logic/market/internal/domain"
)

// FetchResult: nến hợp lệ + số nến bị bỏ vì sai luật domain.
type FetchResult struct {
	Candles []domain.Candle
	Skipped int
}

// MarketProvider: nguồn dữ liệu ngoài (Massive, sau: FMP…).
type MarketProvider interface {
	Name() string
	// FetchCandles lấy nến trong [from, to] (ngày, tính cả hai đầu), tăng dần theo thời gian.
	FetchCandles(ctx context.Context, sym domain.Symbol, tf domain.Timeframe, from, to time.Time) (FetchResult, error)
}
