// Package config: cấu hình lấy từ env, gom thành struct có kiểu.
// Mỗi binary có một struct riêng, chỉ chứa phần nó cần.
package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type Log struct {
	Level  string `env:"LOG_LEVEL" envDefault:"info"`  // debug | info | warn | error
	Format string `env:"LOG_FORMAT" envDefault:"text"` // text | json
}

type DB struct {
	URL      string `env:"DATABASE_URL,required,notEmpty"`
	MaxConns int32  `env:"DB_MAX_CONNS" envDefault:"10"`
}

type HTTP struct {
	Port            string        `env:"PORT" envDefault:"8080"`
	ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

// Market: binary cmd/market.
type Market struct {
	Log  Log
	DB   DB
	HTTP HTTP
}

type Massive struct {
	APIKey            string        `env:"MASSIVE_API_KEY,required,notEmpty"`
	BaseURL           string        `env:"MASSIVE_BASE_URL" envDefault:"https://api.polygon.io"`
	RequestsPerMinute int           `env:"MASSIVE_RPM" envDefault:"5"` // gói free: 5
	Timeout           time.Duration `env:"MASSIVE_TIMEOUT" envDefault:"30s"`
	RetryWait         time.Duration `env:"MASSIVE_RETRY_WAIT" envDefault:"60s"`
	MaxRetries        int           `env:"MASSIVE_MAX_RETRIES" envDefault:"3"`
}

type Schedule struct {
	Symbols  []string      `env:"INGEST_SYMBOLS" envSeparator:"," envDefault:"AAPL,MSFT,NVDA,GOOGL,AMZN"`
	Interval time.Duration `env:"INGEST_INTERVAL" envDefault:"6h"`
	// Chính sách chọn khoảng ngày (xem command.IngestPolicy)
	Backfill         time.Duration `env:"INGEST_BACKFILL" envDefault:"17520h"` // 2 năm
	LookbackDays     int           `env:"INGEST_LOOKBACK_DAYS" envDefault:"5"`
	FullRefreshEvery time.Duration `env:"INGEST_FULL_REFRESH" envDefault:"168h"` // 7 ngày, 0 = tắt
}

// Ingest: binary cmd/ingest.
type Ingest struct {
	Log      Log
	DB       DB
	Massive  Massive
	Schedule Schedule
}

// Load đọc env vào struct T, báo lỗi nếu thiếu biến required.
func Load[T any]() (T, error) {
	var c T
	if err := env.Parse(&c); err != nil {
		return c, fmt.Errorf("config: %w", err)
	}
	return c, nil
}
