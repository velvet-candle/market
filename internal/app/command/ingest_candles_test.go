package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"top1logic/market/internal/app/port"
	"top1logic/market/internal/domain"
)

type fakeProvider struct {
	from, to time.Time
	res      port.FetchResult
	err      error
	calls    int
}

func (f *fakeProvider) Name() string { return "fake" }
func (f *fakeProvider) FetchCandles(_ context.Context, _ domain.Symbol, _ domain.Timeframe, from, to time.Time) (port.FetchResult, error) {
	f.calls++
	f.from, f.to = from, to
	return f.res, f.err
}

type fakeCandles struct {
	latest   time.Time
	hasData  bool
	upserted []domain.Candle
}

func (f *fakeCandles) UpsertCandles(_ context.Context, _ string, c []domain.Candle) (int, error) {
	f.upserted = append(f.upserted, c...)
	return len(c), nil
}
func (f *fakeCandles) LatestCandleTime(context.Context, domain.Symbol, domain.Timeframe) (time.Time, bool, error) {
	return f.latest, f.hasData, nil
}

type fakeRuns struct {
	runs     []port.IngestRun
	lastFull time.Time // zero = chưa có lần backfill/full nào
	saveErr  error
}

func (f *fakeRuns) SaveIngestRun(_ context.Context, r port.IngestRun) error {
	f.runs = append(f.runs, r)
	return f.saveErr
}
func (f *fakeRuns) LastSuccessfulRun(context.Context, domain.Symbol, domain.Timeframe, ...port.IngestMode) (time.Time, bool, error) {
	return f.lastFull, !f.lastFull.IsZero(), nil
}

var today = time.Date(2026, 11, 13, 15, 0, 0, 0, time.UTC)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func newHandler(p *fakeProvider, c *fakeCandles, r *fakeRuns) IngestCandlesHandler {
	h := NewIngestCandlesHandler(p, c, r, IngestPolicy{})
	h.now = func() time.Time { return today }
	return h
}

func TestIngestBackfillWhenEmpty(t *testing.T) {
	c1, _ := domain.NewCandle("AAPL", domain.Day, day(2026, 11, 12), 1, 2, 0.5, 1.5, 10)
	p := &fakeProvider{res: port.FetchResult{Candles: []domain.Candle{c1}, Skipped: 1}}
	c, r := &fakeCandles{}, &fakeRuns{}

	if err := newHandler(p, c, r).Handle(context.Background(), IngestCandles{Symbol: "aapl"}); err != nil {
		t.Fatal(err)
	}
	if !p.to.Equal(day(2026, 11, 12)) || !p.from.Equal(day(2024, 11, 12)) {
		t.Errorf("range = %v..%v", p.from, p.to)
	}
	if len(c.upserted) != 1 || len(r.runs) != 1 {
		t.Fatalf("upserted=%d runs=%d", len(c.upserted), len(r.runs))
	}
	if run := r.runs[0]; run.Mode != port.IngestBackfill || run.Status != port.IngestOK || run.Rows != 1 || run.Skipped != 1 || run.Source != "fake" {
		t.Errorf("run = %+v", run)
	}
}

func TestIngestIncrementalLooksBack(t *testing.T) {
	p := &fakeProvider{}
	c := &fakeCandles{latest: day(2026, 11, 10), hasData: true}
	r := &fakeRuns{lastFull: today.Add(-24 * time.Hour)}
	if err := newHandler(p, c, r).Handle(context.Background(), IngestCandles{Symbol: "AAPL"}); err != nil {
		t.Fatal(err)
	}
	if !p.from.Equal(day(2026, 11, 5)) || !p.to.Equal(day(2026, 11, 12)) {
		t.Errorf("range = %v..%v, want latest-5d..yesterday", p.from, p.to)
	}
	if r.runs[0].Mode != port.IngestIncremental {
		t.Errorf("mode = %s", r.runs[0].Mode)
	}
}

func TestIngestUpToDateStillLooksBack(t *testing.T) {
	p := &fakeProvider{}
	c := &fakeCandles{latest: day(2026, 11, 12), hasData: true}
	r := &fakeRuns{lastFull: today.Add(-time.Hour)}
	if err := newHandler(p, c, r).Handle(context.Background(), IngestCandles{Symbol: "AAPL"}); err != nil {
		t.Fatal(err)
	}
	if p.calls != 1 || !p.from.Equal(day(2026, 11, 7)) {
		t.Errorf("calls=%d from=%v", p.calls, p.from)
	}
}

func TestIngestFullRefreshWhenDue(t *testing.T) {
	p := &fakeProvider{}
	c := &fakeCandles{latest: day(2026, 11, 12), hasData: true}
	r := &fakeRuns{lastFull: today.Add(-8 * 24 * time.Hour)} // quá 7 ngày
	if err := newHandler(p, c, r).Handle(context.Background(), IngestCandles{Symbol: "AAPL"}); err != nil {
		t.Fatal(err)
	}
	if !p.from.Equal(day(2024, 11, 12)) || r.runs[0].Mode != port.IngestFull {
		t.Errorf("from=%v mode=%s, want full 2-year refresh", p.from, r.runs[0].Mode)
	}
}

func TestIngestManualRange(t *testing.T) {
	p := &fakeProvider{}
	from, to := day(2026, 1, 1), day(2026, 1, 31)
	r := &fakeRuns{}
	if err := newHandler(p, &fakeCandles{}, r).Handle(context.Background(), IngestCandles{Symbol: "AAPL", From: &from, To: &to}); err != nil {
		t.Fatal(err)
	}
	if !p.from.Equal(from) || !p.to.Equal(to) || r.runs[0].Mode != port.IngestManual {
		t.Errorf("range=%v..%v mode=%s", p.from, p.to, r.runs[0].Mode)
	}
}

func TestIngestProviderErrorIsRecorded(t *testing.T) {
	boom := errors.New("rate limited")
	r := &fakeRuns{}
	err := newHandler(&fakeProvider{err: boom}, &fakeCandles{}, r).Handle(context.Background(), IngestCandles{Symbol: "AAPL"})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if len(r.runs) != 1 || r.runs[0].Status != port.IngestError || r.runs[0].Error == "" {
		t.Errorf("run = %+v", r.runs)
	}
}

func TestIngestKeepsBothErrorsWhenSaveFails(t *testing.T) {
	boom, saveErr := errors.New("rate limited"), errors.New("db down")
	err := newHandler(&fakeProvider{err: boom}, &fakeCandles{}, &fakeRuns{saveErr: saveErr}).Handle(context.Background(), IngestCandles{Symbol: "AAPL"})
	if !errors.Is(err, boom) || !errors.Is(err, saveErr) {
		t.Fatalf("err = %v", err)
	}
}

func TestIngestInvalidSymbol(t *testing.T) {
	err := newHandler(&fakeProvider{}, &fakeCandles{}, &fakeRuns{}).Handle(context.Background(), IngestCandles{Symbol: "??"})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("err = %v", err)
	}
}
