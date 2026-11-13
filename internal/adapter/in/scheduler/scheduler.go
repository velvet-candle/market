// Package scheduler: adapter vào theo lịch. Mỗi lượt gọi command IngestCandles cho từng mã.
package scheduler

import (
	"context"
	"log/slog"
	"time"

	"top1logic/market/internal/app"
	"top1logic/market/internal/app/command"
)

type Config struct {
	Symbols   []string
	Timeframe string
	Interval  time.Duration // giữa hai lượt
}

type Scheduler struct {
	cfg Config
	app app.App
}

func New(cfg Config, a app.App) *Scheduler { return &Scheduler{cfg: cfg, app: a} }

// Run chạy một lượt ngay, rồi lặp mỗi Interval tới khi ctx bị huỷ.
func (s *Scheduler) Run(ctx context.Context) error {
	slog.Info("scheduler started", "symbols", len(s.cfg.Symbols), "interval", s.cfg.Interval)
	t := time.NewTicker(s.cfg.Interval)
	defer t.Stop()
	for {
		s.runOnce(ctx)
		select {
		case <-ctx.Done():
			slog.Info("scheduler stopped")
			return nil
		case <-t.C:
		}
	}
}

// runOnce: một mã lỗi không làm dừng cả lượt, lỗi đã được ghi vào ingest_runs.
func (s *Scheduler) runOnce(ctx context.Context) {
	start := time.Now()
	failed := 0
	for _, sym := range s.cfg.Symbols {
		if ctx.Err() != nil {
			return
		}
		err := s.app.Commands.IngestCandles.Handle(ctx, command.IngestCandles{Symbol: sym, Timeframe: s.cfg.Timeframe})
		if err != nil && ctx.Err() == nil {
			failed++
			slog.Error("ingest failed", "symbol", sym, "err", err)
			continue
		}
		slog.Info("ingest done", "symbol", sym)
	}
	slog.Info("ingest round finished", "symbols", len(s.cfg.Symbols), "failed", failed, "took", time.Since(start).Round(time.Second))
}
