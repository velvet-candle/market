package massive

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"top1logic/market/internal/domain"
)

func TestFetchCandlesPaginatesAndSkipsInvalid(t *testing.T) {
	var srv *httptest.Server
	calls := 0
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Get("apiKey") != "k" {
			t.Errorf("missing apiKey: %s", r.URL)
		}
		switch calls {
		case 1: // trang 1: một nến hợp lệ (2026-11-05 00:00 NY = 05:00 UTC), một nến sai luật
			fmt.Fprintf(w, `{"status":"OK","results":[
				{"t":1793854800000,"o":353.89,"h":355.38,"l":342.06,"c":344.17,"v":75678945},
				{"t":1793941200000,"o":10,"h":5,"l":1,"c":2,"v":1}],
				"next_url":"%s/v2/aggs/next?cursor=abc"}`, srv.URL)
		case 2: // bị rate limit một lần
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"status":"ERROR","error":"too many"}`)
		default: // trang 2
			if r.URL.Query().Get("cursor") != "abc" {
				t.Errorf("cursor lost: %s", r.URL)
			}
			fmt.Fprint(w, `{"status":"OK","results":[{"t":1794200400000,"o":344.99,"h":352.33,"l":344.78,"c":350.69,"v":48753052}]}`)
		}
	}))
	defer srv.Close()

	c := New(Config{BaseURL: srv.URL, APIKey: "k", Timeout: time.Second, RetryWait: time.Millisecond, MaxRetries: 2})
	from := time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	res, err := c.FetchCandles(context.Background(), "AAPL", domain.Day, from, from.AddDate(0, 0, 5))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Candles) != 2 || res.Skipped != 1 || calls != 3 {
		t.Fatalf("candles=%d skipped=%d calls=%d", len(res.Candles), res.Skipped, calls)
	}
	if got := res.Candles[0].Time; !got.Equal(from) {
		t.Errorf("trading day = %v, want %v", got, from)
	}
	if got := res.Candles[1].Time; !got.Equal(time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("second candle day = %v", got)
	}
}

func TestFetchCandlesErrorHidesKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"status":"ERROR","error":"not entitled"}`)
	}))
	defer srv.Close()
	c := New(Config{BaseURL: srv.URL, APIKey: "secret", Timeout: time.Second})
	_, err := c.FetchCandles(context.Background(), "AAPL", domain.Day, time.Now(), time.Now())
	if err == nil {
		t.Fatal("want error")
	}
	if got := err.Error(); got != "massive: http 403: not entitled" {
		t.Errorf("err = %q", got)
	}
}
