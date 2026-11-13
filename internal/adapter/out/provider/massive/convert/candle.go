// Package convert: chuyển đổi dữ liệu Massive → domain.
//
// Quy ước tên: To<AppType> (Massive → app).
package convert

import (
	"time"
	_ "time/tzdata" // nhúng múi giờ để chạy được cả trong image không có tzdata

	"top1logic/market/internal/domain"
)

var newYork = mustLoad("America/New_York")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// TradingDay: Massive trả nến ngày tại 00:00 giờ New York (ví dụ 05:00 UTC mùa đông).
// Chuẩn hoá về ngày giao dịch đó lúc 00:00 UTC để khoá (symbol, timeframe, ts) ổn định.
func TradingDay(unixMilli int64) time.Time {
	t := time.UnixMilli(unixMilli).In(newYork)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// ToCandle: một bar → domain.Candle, kiểm luật OHLC của domain.
func ToCandle(sym domain.Symbol, tf domain.Timeframe, t int64, o, h, l, c, v float64) (domain.Candle, error) {
	return domain.NewCandle(sym, tf, TradingDay(t), o, h, l, c, v)
}
