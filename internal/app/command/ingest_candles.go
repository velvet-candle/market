package command

import (
	"context"
	"errors"
	"fmt"
	"time"

	"top1logic/market/internal/app/port"
	"top1logic/market/internal/domain"
)

// IngestPolicy: cách chọn khoảng ngày khi không chỉ định From.
type IngestPolicy struct {
	// Backfill: độ dài lịch sử khi nạp từ đầu hoặc nạp lại toàn bộ (gói free của Massive cho 2 năm).
	Backfill time.Duration
	// Lookback: lượt incremental bắt đầu từ nến cuối lùi lại chừng này ngày,
	// để lấp ngày nguồn trả thiếu hoặc sửa muộn. Upsert nên lấy trùng không sao.
	Lookback int
	// FullRefreshEvery: quá chừng này kể từ lần backfill/full thành công gần nhất thì nạp lại toàn bộ,
	// để giá adjusted khớp lại sau chia tách / cổ tức (Massive tính lại cả lịch sử). 0 = tắt.
	FullRefreshEvery time.Duration
}

var DefaultIngestPolicy = IngestPolicy{
	Backfill:         2 * 365 * 24 * time.Hour,
	Lookback:         5,
	FullRefreshEvery: 7 * 24 * time.Hour,
}

type IngestCandles struct {
	Symbol    string
	Timeframe string
	// From, To: ngày (UTC 00:00). To nil = hôm qua (nến ngày chỉ chốt sau giờ đóng cửa,
	// gói free cũng không cho lấy hôm nay). From có giá trị = mode manual, nil thì theo IngestPolicy:
	//   chưa có nến                         → backfill:    To - Backfill
	//   quá FullRefreshEvery từ lần đầy đủ   → full:        To - Backfill
	//   còn lại                             → incremental: nến cuối - Lookback ngày
	From, To *time.Time
}

type IngestCandlesHandler struct {
	provider port.MarketProvider
	candles  port.CandleRepository
	runs     port.IngestRunRepository
	policy   IngestPolicy
	now      func() time.Time
}

// NewIngestCandlesHandler: policy rỗng thì dùng DefaultIngestPolicy.
func NewIngestCandlesHandler(p port.MarketProvider, c port.CandleRepository, r port.IngestRunRepository, policy IngestPolicy) IngestCandlesHandler {
	if policy == (IngestPolicy{}) {
		policy = DefaultIngestPolicy
	}
	return IngestCandlesHandler{provider: p, candles: c, runs: r, policy: policy, now: time.Now}
}

// Handle: chọn khoảng → lấy nến từ provider → upsert → ghi ingest_runs. Chỉ trả error (CQS).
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

	run := port.IngestRun{Source: h.provider.Name(), Symbol: sym, Timeframe: tf}
	if err := h.plan(ctx, &run, cmd.From, cmd.To); err != nil {
		return err
	}
	if run.From.After(run.To) {
		return fmt.Errorf("%w: from > to", domain.ErrInvalidInput)
	}

	run.StartedAt = h.now().UTC()
	runErr := h.ingest(ctx, &run)
	run.FinishedAt = h.now().UTC()
	run.Status = port.IngestOK
	if runErr != nil {
		run.Status, run.Error = port.IngestError, runErr.Error()
	}
	if err := h.runs.SaveIngestRun(ctx, run); err != nil {
		// giữ cả lỗi nạp lẫn lỗi ghi nhật ký, không để cái sau che cái trước
		return errors.Join(runErr, fmt.Errorf("save ingest run: %w", err))
	}
	return runErr
}

func (h IngestCandlesHandler) ingest(ctx context.Context, run *port.IngestRun) error {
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

// plan điền Mode, From, To cho run theo IngestPolicy.
func (h IngestCandlesHandler) plan(ctx context.Context, run *port.IngestRun, from, to *time.Time) error {
	run.To = truncateDay(h.now()).AddDate(0, 0, -1)
	if to != nil {
		run.To = truncateDay(*to)
	}
	full := truncateDay(run.To.Add(-h.policy.Backfill))

	if from != nil {
		run.Mode, run.From = port.IngestManual, truncateDay(*from)
		return nil
	}

	latest, ok, err := h.candles.LatestCandleTime(ctx, run.Symbol, run.Timeframe)
	if err != nil {
		return fmt.Errorf("latest candle %s: %w", run.Symbol, err)
	}
	if !ok {
		run.Mode, run.From = port.IngestBackfill, full
		return nil
	}

	if h.policy.FullRefreshEvery > 0 {
		last, ok, err := h.runs.LastSuccessfulRun(ctx, run.Symbol, run.Timeframe, port.IngestBackfill, port.IngestFull)
		if err != nil {
			return fmt.Errorf("last full run %s: %w", run.Symbol, err)
		}
		if !ok || h.now().Sub(last) >= h.policy.FullRefreshEvery {
			run.Mode, run.From = port.IngestFull, full
			return nil
		}
	}

	run.Mode = port.IngestIncremental
	run.From = truncateDay(latest).AddDate(0, 0, -h.policy.Lookback)
	if run.From.After(run.To) {
		run.From = run.To
	}
	return nil
}

func truncateDay(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
