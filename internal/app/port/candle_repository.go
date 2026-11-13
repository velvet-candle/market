package port

import (
	"context"
	"time"

	"top1logic/market/internal/domain"
)

// CandleRepository: phía ghi (CQRS), làm việc với domain.Candle.
type CandleRepository interface {
	// UpsertCandles ghi đè theo khoá (symbol, timeframe, ts), trả số dòng đã ghi.
	UpsertCandles(ctx context.Context, source string, candles []domain.Candle) (int, error)
	// LatestCandleTime: thời điểm nến mới nhất, ok=false nếu chưa có nến nào.
	LatestCandleTime(ctx context.Context, sym domain.Symbol, tf domain.Timeframe) (t time.Time, ok bool, err error)
}
