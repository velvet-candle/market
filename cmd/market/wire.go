package main

import (
	"context"

	"top1logic/market/internal/adapter/out/postgres"
	"top1logic/market/internal/app"
	"top1logic/market/internal/platform/config"
	"top1logic/market/internal/platform/database"
)

// wireApp là composition root phía trong: tạo adapter out rồi app.New.
// Không biết gì về http/grpc; adapter vào được gắn ở main.go.
// cleanup đóng tài nguyên theo thứ tự ngược lại.
func wireApp(ctx context.Context, cfg config.Market) (a app.App, cleanup func(), err error) {
	pool, err := database.NewPool(ctx, cfg.DB)
	if err != nil {
		return app.App{}, nil, err
	}
	if err := postgres.Migrate(ctx, pool); err != nil {
		pool.Close()
		return app.App{}, nil, err
	}

	store := postgres.NewStore(pool)
	a = app.New(app.Deps{CandleReadModel: store})

	return a, pool.Close, nil
}
