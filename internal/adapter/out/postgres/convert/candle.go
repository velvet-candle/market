package convert

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"top1logic/market/internal/adapter/out/postgres/sqlc"
	"top1logic/market/internal/domain"
)

// FromCandles: []domain.Candle → mảng song song cho câu UpsertCandles.
func FromCandles(source string, in []domain.Candle) sqlc.UpsertCandlesParams {
	p := sqlc.UpsertCandlesParams{
		Source:     source,
		Symbols:    make([]string, len(in)),
		Timeframes: make([]string, len(in)),
		Ts:         make([]time.Time, len(in)),
		Opens:      make([]float64, len(in)),
		Highs:      make([]float64, len(in)),
		Lows:       make([]float64, len(in)),
		Closes:     make([]float64, len(in)),
		Volumes:    make([]float64, len(in)),
	}
	for i, c := range in {
		p.Symbols[i], p.Timeframes[i], p.Ts[i] = c.Symbol.String(), c.Timeframe.String(), c.Time
		p.Opens[i], p.Highs[i], p.Lows[i], p.Closes[i], p.Volumes[i] = c.Open, c.High, c.Low, c.Close, c.Volume
	}
	return p
}

// FromIngestRun: domain.IngestRun → tham số InsertIngestRun.
func FromIngestRun(r domain.IngestRun) sqlc.InsertIngestRunParams {
	return sqlc.InsertIngestRunParams{
		Source: r.Source, Symbol: r.Symbol.String(), Timeframe: r.Timeframe.String(),
		RangeFrom: r.From, RangeTo: r.To, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt,
		Status: string(r.Status), Rows: int32(r.Rows), Skipped: int32(r.Skipped),
		Error: pgtype.Text{String: r.Error, Valid: r.Error != ""},
	}
}
