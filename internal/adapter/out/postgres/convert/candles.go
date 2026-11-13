// Package convert: chuyển đổi app ↔ sqlc (params, row). Repo / read model chỉ gọi convert.
// Phía đọc: candles.go (view), phía ghi: candle.go (domain).
//
// Quy ước tên, luôn gọi theo type của app (domain / view / port):
//
//	To<AppType>    sqlc row → app
//	From<AppType>  app → sqlc params
package convert

import (
	"github.com/jackc/pgx/v5/pgtype"

	"top1logic/market/internal/adapter/out/postgres/sqlc"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/app/view"
)

// FromCandleFilter: port.CandleFilter → tham số câu ListCandles.
func FromCandleFilter(f port.CandleFilter) sqlc.ListCandlesParams {
	return sqlc.ListCandlesParams{
		Symbol: f.Symbol.String(), Timeframe: f.Timeframe.String(),
		FromTs: f.From, ToTs: f.To, Lim: int32(f.Limit),
	}
}

// FromSeriesFilter: port.SeriesFilter → tham số ListSeries (nil = không lọc).
func FromSeriesFilter(f port.SeriesFilter) sqlc.ListSeriesParams {
	p := sqlc.ListSeriesParams{Lim: int32(f.Limit), Off: int32(f.Offset)}
	if len(f.Symbols) > 0 {
		p.Symbols = make([]string, len(f.Symbols))
		for i, s := range f.Symbols {
			p.Symbols[i] = s.String()
		}
	}
	if f.Timeframe != nil {
		p.Timeframe = pgtype.Text{String: f.Timeframe.String(), Valid: true}
	}
	return p
}

func ToCandleView(r sqlc.ListCandlesRow) view.Candle {
	return view.Candle{Time: r.Ts.UTC(), Open: r.Open, High: r.High, Low: r.Low, Close: r.Close, Volume: r.Volume}
}

func ToCandleViews(rows []sqlc.ListCandlesRow) []view.Candle {
	out := make([]view.Candle, len(rows))
	for i, r := range rows {
		out[i] = ToCandleView(r)
	}
	return out
}

func ToSeriesView(r sqlc.ListSeriesRow) view.Series {
	return view.Series{Symbol: r.Symbol, Timeframe: r.Timeframe, Count: r.Count, First: r.First.UTC(), Last: r.Last.UTC()}
}

func ToSeriesViews(rows []sqlc.ListSeriesRow) []view.Series {
	out := make([]view.Series, len(rows))
	for i, r := range rows {
		out[i] = ToSeriesView(r)
	}
	return out
}
