package postgres

import (
	"context"

	"top1logic/market/internal/adapter/out/postgres/convert"
	"top1logic/market/internal/app/port"
	"top1logic/market/internal/domain"
)

var _ port.IngestRunRepository = (*Store)(nil)

func (s *Store) SaveIngestRun(ctx context.Context, r domain.IngestRun) error {
	return s.q.InsertIngestRun(ctx, convert.FromIngestRun(r))
}
