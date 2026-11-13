// ingest: worker kéo nến từ Massive vào DB market theo lịch.
//
//	main.go  vòng đời: config → logging → wireApp → dựng và chạy các adapter vào → tắt êm
//	wire.go  composition root: adapter out → app.New(Deps)
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	"top1logic/market/internal/adapter/in/scheduler"
	"top1logic/market/internal/domain"
	"top1logic/market/internal/platform/config"
	"top1logic/market/internal/platform/logging"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("ingest exited", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load[config.Ingest]()
	if err != nil {
		return err
	}
	logging.Setup(cfg.Log)

	a, cleanup, err := wireApp(ctx, cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	g, ctx := errgroup.WithContext(ctx)

	// Scheduler
	sched := scheduler.New(scheduler.Config{
		Symbols:   cfg.Schedule.Symbols,
		Timeframe: domain.Day.String(),
		Interval:  cfg.Schedule.Interval,
	}, a)
	g.Go(func() error { return sched.Run(ctx) })

	return g.Wait()
}
