// Package massive: adapter MarketProvider cho Massive (trước là Polygon.io).
package massive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"top1logic/market/internal/adapter/out/provider/massive/convert"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/domain"
)

type Config struct {
	BaseURL           string        // https://api.polygon.io (api.massive.com cũng được nếu mạng tới được)
	APIKey            string        //
	RequestsPerMinute int           // gói free: 5
	Timeout           time.Duration // mỗi request
	RetryWait         time.Duration // chờ khi bị 429
	MaxRetries        int
}

type Client struct {
	cfg  Config
	http *http.Client

	mu   sync.Mutex
	last time.Time // lần gửi request gần nhất, để giãn cách theo RequestsPerMinute
}

var _ port.MarketProvider = (*Client)(nil)

func New(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

func (c *Client) Name() string { return "massive" }

func (c *Client) FetchCandles(ctx context.Context, sym domain.Symbol, tf domain.Timeframe, from, to time.Time) (port.FetchResult, error) {
	span, err := timespan(tf)
	if err != nil {
		return port.FetchResult{}, err
	}
	next := fmt.Sprintf("%s/v2/aggs/ticker/%s/range/1/%s/%s/%s?adjusted=true&sort=asc&limit=50000",
		c.cfg.BaseURL, url.PathEscape(sym.String()), span, from.Format(time.DateOnly), to.Format(time.DateOnly))

	var res port.FetchResult
	for next != "" { // kết quả dài thì Massive phân trang qua next_url
		page, err := c.get(ctx, next)
		if err != nil {
			return res, err
		}
		for _, b := range page.Results {
			candle, err := convert.ToCandle(sym, tf, b.T, b.O, b.H, b.L, b.C, b.V)
			if err != nil {
				slog.WarnContext(ctx, "massive: skip invalid bar", "symbol", sym, "err", err)
				res.Skipped++
				continue
			}
			res.Candles = append(res.Candles, candle)
		}
		next = page.NextURL
	}
	return res, nil
}

func timespan(tf domain.Timeframe) (string, error) {
	switch tf {
	case domain.Day:
		return "day", nil
	}
	return "", fmt.Errorf("massive: unsupported timeframe %q", tf)
}

// get gửi một request (đã giãn cách), thử lại khi 429.
func (c *Client) get(ctx context.Context, rawURL string) (aggsResponse, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return aggsResponse{}, err
	}
	q := u.Query()
	q.Set("apiKey", c.cfg.APIKey)
	u.RawQuery = q.Encode()

	for attempt := 0; ; attempt++ {
		if err := c.wait(ctx); err != nil {
			return aggsResponse{}, err
		}
		body, status, err := c.do(ctx, u.String())
		if err != nil {
			return aggsResponse{}, err
		}
		if status == http.StatusTooManyRequests && attempt < c.cfg.MaxRetries {
			slog.WarnContext(ctx, "massive: rate limited, waiting", "wait", c.cfg.RetryWait)
			if err := sleep(ctx, c.cfg.RetryWait); err != nil {
				return aggsResponse{}, err
			}
			continue
		}
		var r aggsResponse
		if err := json.Unmarshal(body, &r); err != nil {
			return aggsResponse{}, fmt.Errorf("massive: http %d: decode: %w", status, err)
		}
		if status != http.StatusOK || r.Status == "ERROR" {
			return aggsResponse{}, fmt.Errorf("massive: http %d: %s", status, firstNonEmpty(r.Error, r.Message, r.Status))
		}
		return r, nil
	}
}

func (c *Client) do(ctx context.Context, u string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // bỏ URL khỏi lỗi để không lộ apiKey trong log
		}
		return nil, 0, fmt.Errorf("massive: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	return body, resp.StatusCode, err
}

// wait giãn cách request theo RequestsPerMinute (dùng chung cho mọi goroutine).
func (c *Client) wait(ctx context.Context) error {
	if c.cfg.RequestsPerMinute <= 0 {
		return nil
	}
	gap := time.Minute / time.Duration(c.cfg.RequestsPerMinute)
	c.mu.Lock()
	at := c.last.Add(gap)
	if now := time.Now(); at.Before(now) {
		at = now
	}
	c.last = at
	c.mu.Unlock()
	return sleep(ctx, time.Until(at))
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return "unknown error"
}
