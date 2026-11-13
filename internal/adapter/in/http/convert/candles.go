// Package convert: chuyển đổi contract HTTP (api/market/oapigen/server) ↔ app.
//
// Quy ước tên, luôn gọi theo type của app (domain / view / query / port):
//
//	To<AppType>    contract → app
//	From<AppType>  app → contract
package convert

import (
	"top1logic/api/market/oapigen/server"
	"top1logic/market/internal/app/query"
	"top1logic/market/internal/app/view"
)

// ToGetCandlesQuery: tham số request → query.GetCandles.
func ToGetCandlesQuery(p server.GetCandlesParams) query.GetCandles {
	q := query.GetCandles{Symbol: p.Symbol, From: p.From, To: p.To}
	if p.Timeframe != nil {
		q.Timeframe = string(*p.Timeframe)
	}
	if p.Limit != nil {
		q.Limit = *p.Limit
	}
	return q
}

// FromGetCandlesResult: kết quả query → body 200.
func FromGetCandlesResult(r query.GetCandlesResult) server.GetCandles200JSONResponse {
	return server.GetCandles200JSONResponse{
		Symbol:    r.Symbol.String(),
		Timeframe: server.Timeframe(r.Timeframe),
		Candles:   FromCandleViews(r.Candles),
	}
}

func FromCandleView(c view.Candle) server.Candle {
	return server.Candle{T: c.Time, O: c.Open, H: c.High, L: c.Low, C: c.Close, V: c.Volume}
}

func FromCandleViews(in []view.Candle) []server.Candle {
	out := make([]server.Candle, len(in))
	for i, c := range in {
		out[i] = FromCandleView(c)
	}
	return out
}

// ToListSeriesQuery: tham số request → query.ListSeries.
func ToListSeriesQuery(p server.ListSeriesParams) query.ListSeries {
	var q query.ListSeries
	if p.Symbols != nil {
		q.Symbols = *p.Symbols
	}
	if p.Timeframe != nil {
		q.Timeframe = string(*p.Timeframe)
	}
	if p.Limit != nil {
		q.Limit = *p.Limit
	}
	if p.Offset != nil {
		q.Offset = *p.Offset
	}
	return q
}

func FromSeriesView(s view.Series) server.Series {
	return server.Series{Symbol: s.Symbol, Timeframe: server.Timeframe(s.Timeframe), Count: s.Count, First: s.First, Last: s.Last}
}

func FromSeriesViews(in []view.Series) []server.Series {
	out := make([]server.Series, len(in))
	for i, s := range in {
		out[i] = FromSeriesView(s)
	}
	return out
}
