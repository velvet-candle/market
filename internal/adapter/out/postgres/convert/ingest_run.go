package convert

import (
	"github.com/jackc/pgx/v5/pgtype"

	"top1logic/market/internal/adapter/out/postgres/sqlc"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/domain"
)

// FromIngestRun: port.IngestRun → tham số InsertIngestRun.
func FromIngestRun(r port.IngestRun) sqlc.InsertIngestRunParams {
	return sqlc.InsertIngestRunParams{
		Source: r.Source, Symbol: r.Symbol.String(), Timeframe: r.Timeframe.String(), Mode: string(r.Mode),
		RangeFrom: r.From, RangeTo: r.To, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt,
		Status: string(r.Status), Rows: int32(r.Rows), Skipped: int32(r.Skipped),
		Error: pgtype.Text{String: r.Error, Valid: r.Error != ""},
	}
}

// FromLastRunQuery: tham số câu LastSuccessfulRun.
func FromLastRunQuery(sym domain.Symbol, tf domain.Timeframe, modes []port.IngestMode) sqlc.LastSuccessfulRunParams {
	ms := make([]string, len(modes))
	for i, m := range modes {
		ms[i] = string(m)
	}
	return sqlc.LastSuccessfulRunParams{Symbol: sym.String(), Timeframe: tf.String(), Modes: ms}
}
