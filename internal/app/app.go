// Package app: các use case của market, tách ghi (command) và đọc (query).
package app

import (
	"top1logic/market/internal/app/command"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/app/query"
)

type App struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	IngestCandles command.IngestCandlesHandler
}

type Queries struct {
	GetCandles query.GetCandlesHandler
	ListSeries query.ListSeriesHandler
}

// Deps: các port app cần. Composition root (cmd/*/wire.go) truyền adapter vào.
// Binary nào không dùng port nào thì để nil (market không cần provider, ingest không cần read model);
// handler dùng port đó sẽ không được gọi trong binary ấy.
type Deps struct {
	// đọc
	CandleReadModel port.CandleReadModel
	// ghi
	CandleRepository    port.CandleRepository
	IngestRunRepository port.IngestRunRepository
	MarketProvider      port.MarketProvider

	// cấu hình use case (không phải port); rỗng thì dùng mặc định
	IngestPolicy command.IngestPolicy
}

func New(d Deps) App {
	return App{
		Commands: Commands{
			IngestCandles: command.NewIngestCandlesHandler(d.MarketProvider, d.CandleRepository, d.IngestRunRepository, d.IngestPolicy),
		},
		Queries: Queries{
			GetCandles: query.NewGetCandlesHandler(d.CandleReadModel),
			ListSeries: query.NewListSeriesHandler(d.CandleReadModel),
		},
	}
}
