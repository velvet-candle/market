// market: API đọc dữ liệu thị trường.
//
//	main.go  vòng đời: config → logging → wireApp → dựng và chạy các server → tắt êm
//	wire.go  composition root: adapter out → app.New(Deps), không biết http/grpc
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	httpin "top1logic/market/internal/adapter/in/http"
	"top1logic/market/internal/platform/config"
	"top1logic/market/internal/platform/httpserver"
	"top1logic/market/internal/platform/logging"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("market exited", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load[config.Market]()
	if err != nil {
		return err
	}
	logging.Setup(cfg.Log)

	a, cleanup, err := wireApp(ctx, cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	// Adapter vào: mỗi server dùng chung App, tự có Run(ctx).
	// Một server lỗi thì ctx bị huỷ, server còn lại tắt êm theo.
	g, ctx := errgroup.WithContext(ctx)

	// HTTP
	httpSrv := httpserver.New(cfg.HTTP, httpin.NewRouter(a))
	g.Go(func() error { return httpSrv.Run(ctx) })

	// gRPC (sau)
	// grpcSrv := grpcserver.New(cfg.GRPC, grpcin.NewServer(a))
	// g.Go(func() error { return grpcSrv.Run(ctx) })

	return g.Wait()
}
