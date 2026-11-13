package command

import (
	"context"
	"fmt"
	"time"

	"top1logic/market/internal/app/port"
	"top1logic/market/internal/domain"
)

// DefaultBackfill: chưa có nến nào thì nạp ngược lại chừng này (gói free của Massive cho 2 năm).
const DefaultBackfill = 2 * 365 * 24 * time.Hour

type IngestCandles struct {
	Symbol    string
	Timeframe string
	// From, To: ngày (UTC 00:00). Nil thì tự chọn:
	//   From = ngày sau nến mới nhất, hoặc To - DefaultBackfill nếu chưa có nến
	//   To   = hôm qua (nến ngày chỉ chốt sau khi sàn đóng cửa; gói free cũng không cho lấy hôm nay)
	From, To *time.Time
}

type IngestCandlesHandler struct {
	provider port.MarketProvider
	candles  port.CandleRepository
	runs     port.IngestRunRepository
	now      func() time.Time
}

func NewIngestCandlesHandler(p port.MarketProvider, c port.CandleRepository, r port.IngestRunRepository) IngestCandlesHandler {
	return IngestCandlesHandler{provider: p, candles: c, runs: r, now: time.Now}
}

// Handle: lấy nến từ provider → upsert → ghi ingest_runs. Chỉ trả error (CQS).
// TODO(chốt sau): upsert và ghi run chưa chung transaction (port TxRunner).
func (h IngestCandlesHandler) Handle(ctx context.Context, cmd IngestCandles) error {
	sym, err := domain.NewSymbol(cmd.Symbol)
	if err != nil {
		return err
	}
	tf, err := domain.NewTimeframe(cmd.Timeframe)
	if err != nil {
		return err
	}

	from, to, err := h.resolveRange(ctx, sym, tf, cmd.From, cmd.To)
	if err != nil {
		return err
	}
	if from.After(to) {
		return nil // đã cập nhật tới hôm nay, không có gì để nạp
	}

	run := domain.IngestRun{
		Source: h.provider.Name(), Symbol: sym, Timeframe: tf,
		From: from, To: to, StartedAt: h.now().UTC(),
	}
	runErr := h.ingest(ctx, &run)

	run.FinishedAt = h.now().UTC()
	run.Status = domain.IngestOK
	if runErr != nil {
		run.Status, run.Error = domain.IngestError, runErr.Error()
	}
	if err := h.runs.SaveIngestRun(ctx, run); err != nil {
		return fmt.Errorf("save ingest run: %w", err)
	}
	return runErr
}

func (h IngestCandlesHandler) ingest(ctx context.Context, run *domain.IngestRun) error {
	res, err := h.provider.FetchCandles(ctx, run.Symbol, run.Timeframe, run.From, run.To)
	if err != nil {
		return fmt.Errorf("fetch %s: %w", run.Symbol, err)
	}
	run.Skipped = res.Skipped
	if len(res.Candles) == 0 {
		return nil
	}
	n, err := h.candles.UpsertCandles(ctx, h.provider.Name(), res.Candles)
	if err != nil {
		return fmt.Errorf("upsert %s: %w", run.Symbol, err)
	}
	run.Rows = n
	return nil
}

func (h IngestCandlesHandler) resolveRange(ctx context.Context, sym domain.Symbol, tf domain.Timeframe, from, to *time.Time) (time.Time, time.Time, error) {
	end := truncateDay(h.now()).AddDate(0, 0, -1)
	if to != nil {
		end = truncateDay(*to)
	}
	if from != nil {
		return truncateDay(*from), end, nil
	}
	latest, ok, err := h.candles.LatestCandleTime(ctx, sym, tf)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("latest candle %s: %w", sym, err)
	}
	if !ok {
		return truncateDay(end.Add(-DefaultBackfill)), end, nil
	}
	return truncateDay(latest).AddDate(0, 0, 1), end, nil
}

func truncateDay(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
