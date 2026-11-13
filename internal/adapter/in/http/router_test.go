package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"top1logic/market/internal/app"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/app/view"
)

// fakeReadModel thay cho Postgres để test router không cần DB.
type fakeReadModel struct{ got port.CandleFilter }

func (f *fakeReadModel) ListCandles(_ context.Context, flt port.CandleFilter) ([]view.Candle, error) {
	f.got = flt
	return []view.Candle{{Time: time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC), Open: 1, High: 2, Low: 0.5, Close: 1.5, Volume: 10}}, nil
}

func (f *fakeReadModel) ListSeries(context.Context) ([]view.Series, error) { return nil, nil }

func do(t *testing.T, h http.Handler, path string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec.Code, body
}

func TestRouter(t *testing.T) {
	rm := &fakeReadModel{}
	r := NewRouter(app.New(app.Deps{CandleReadModel: rm}))

	if code, body := do(t, r, "/v1/candles?symbol=aapl&limit=5"); code != 200 || body["symbol"] != "AAPL" || len(body["candles"].([]any)) != 1 {
		t.Errorf("candles: %d %v", code, body)
	}
	if rm.got.Limit != 5 || rm.got.Symbol != "AAPL" {
		t.Errorf("filter not mapped: %+v", rm.got)
	}
	if code, body := do(t, r, "/v1/candles"); code != 400 || body["error"] == nil {
		t.Errorf("missing symbol: %d %v", code, body)
	}
	if code, body := do(t, r, "/v1/candles?symbol=AAPL&timeframe=1h"); code != 400 || body["error"] == nil {
		t.Errorf("bad timeframe: %d %v", code, body)
	}
	if code, _ := do(t, r, "/v1/series"); code != 200 {
		t.Errorf("series: %d", code)
	}
	for _, p := range []string{"/health", "/docs", "/openapi.json"} {
		if code, _ := do(t, r, p); code != 200 {
			t.Errorf("%s: %d", p, code)
		}
	}
}
