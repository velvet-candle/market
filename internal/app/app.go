// Package app: các use case của market, tách ghi (command) và đọc (query).
package app

import (
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/app/query"
)

type App struct {
	Commands Commands
	Queries  Queries
}

// Commands: thêm IngestCandles ở bước ingest.
type Commands struct{}

type Queries struct {
	GetCandles query.GetCandlesHandler
	ListSeries query.ListSeriesHandler
}

// Deps: các port app cần. Composition root (cmd/*/wire.go) truyền adapter vào.
// Binary nào không dùng port nào thì để nil, handler liên quan sẽ không được gọi.
type Deps struct {
	CandleReadModel port.CandleReadModel
}

func New(d Deps) App {
	return App{
		Queries: Queries{
			GetCandles: query.NewGetCandlesHandler(d.CandleReadModel),
			ListSeries: query.NewListSeriesHandler(d.CandleReadModel),
		},
	}
}
