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

type fakeRuns struct{ runs []domain.IngestRun }

func (f *fakeRuns) SaveIngestRun(_ context.Context, r domain.IngestRun) error {
	f.runs = append(f.runs, r)
	return nil
}

var today = time.Date(2026, 11, 13, 15, 0, 0, 0, time.UTC)

func newHandler(p *fakeProvider, c *fakeCandles, r *fakeRuns) IngestCandlesHandler {
	h := NewIngestCandlesHandler(p, c, r)
	h.now = func() time.Time { return today }
	return h
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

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
	if run := r.runs[0]; run.Status != domain.IngestOK || run.Rows != 1 || run.Skipped != 1 || run.Source != "fake" {
		t.Errorf("run = %+v", run)
	}
}

func TestIngestIncrementalFromLatest(t *testing.T) {
	p := &fakeProvider{}
	c := &fakeCandles{latest: day(2026, 11, 10), hasData: true}
	if err := newHandler(p, c, &fakeRuns{}).Handle(context.Background(), IngestCandles{Symbol: "AAPL"}); err != nil {
		t.Fatal(err)
	}
	if !p.from.Equal(day(2026, 11, 11)) {
		t.Errorf("from = %v, want day after latest", p.from)
	}
}

func TestIngestUpToDateSkipsProvider(t *testing.T) {
	p := &fakeProvider{}
	c := &fakeCandles{latest: day(2026, 11, 12), hasData: true}
	r := &fakeRuns{}
	if err := newHandler(p, c, r).Handle(context.Background(), IngestCandles{Symbol: "AAPL"}); err != nil {
		t.Fatal(err)
	}
	if p.calls != 0 || len(r.runs) != 0 {
		t.Errorf("calls=%d runs=%d, want 0", p.calls, len(r.runs))
	}
}

func TestIngestProviderErrorIsRecorded(t *testing.T) {
	boom := errors.New("rate limited")
	p := &fakeProvider{err: boom}
	r := &fakeRuns{}
	err := newHandler(p, &fakeCandles{}, r).Handle(context.Background(), IngestCandles{Symbol: "AAPL"})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if len(r.runs) != 1 || r.runs[0].Status != domain.IngestError || r.runs[0].Error == "" {
		t.Errorf("run = %+v", r.runs)
	}
}

func TestIngestInvalidSymbol(t *testing.T) {
	err := newHandler(&fakeProvider{}, &fakeCandles{}, &fakeRuns{}).Handle(context.Background(), IngestCandles{Symbol: "??"})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("err = %v", err)
	}
}
