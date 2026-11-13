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

// Load đọc env vào struct T, báo lỗi nếu thiếu biến required.
func Load[T any]() (T, error) {
	var c T
	if err := env.Parse(&c); err != nil {
		return c, fmt.Errorf("config: %w", err)
	}
	return c, nil
}
