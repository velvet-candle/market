package main

import (
	"context"

	"top1logic/market/internal/adapter/out/postgres"
	"top1logic/market/internal/adapter/out/provider/massive"
	"top1logic/market/internal/app"
	"top1logic/market/internal/app/command"
	"top1logic/market/internal/platform/config"
	"top1logic/market/internal/platform/database"
)

// wireApp là composition root của ingest: adapter out → app.New.
// Ingest không chạy migration; binary market làm việc đó (compose: ingest chờ market healthy).
func wireApp(ctx context.Context, cfg config.Ingest) (a app.App, cleanup func(), err error) {
	pool, err := database.NewPool(ctx, cfg.DB)
	if err != nil {
		return app.App{}, nil, err
	}

	store := postgres.NewStore(pool)
	provider := massive.New(massive.Config{
		BaseURL:           cfg.Massive.BaseURL,
		APIKey:            cfg.Massive.APIKey,
		RequestsPerMinute: cfg.Massive.RequestsPerMinute,
		Timeout:           cfg.Massive.Timeout,
		RetryWait:         cfg.Massive.RetryWait,
		MaxRetries:        cfg.Massive.MaxRetries,
	})
	a = app.New(app.Deps{
		CandleRepository:    store,
		IngestRunRepository: store,
		MarketProvider:      provider,
		IngestPolicy: command.IngestPolicy{
			Backfill:         cfg.Schedule.Backfill,
			Lookback:         cfg.Schedule.LookbackDays,
			FullRefreshEvery: cfg.Schedule.FullRefreshEvery,
		},
	})

	return a, pool.Close, nil
}
