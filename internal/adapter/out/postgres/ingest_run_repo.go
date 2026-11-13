package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"top1logic/market/internal/adapter/out/postgres/convert"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/domain"
)

var _ port.IngestRunRepository = (*Store)(nil)

func (s *Store) SaveIngestRun(ctx context.Context, r port.IngestRun) error {
	return s.q.InsertIngestRun(ctx, convert.FromIngestRun(r))
}

func (s *Store) LastSuccessfulRun(ctx context.Context, sym domain.Symbol, tf domain.Timeframe, modes ...port.IngestMode) (time.Time, bool, error) {
	t, err := s.q.LastSuccessfulRun(ctx, convert.FromLastRunQuery(sym, tf, modes))
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return t.UTC(), true, nil
}
