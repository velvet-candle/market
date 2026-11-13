package port

import (
	"context"

	"top1logic/market/internal/domain"
)

type IngestRunRepository interface {
	SaveIngestRun(ctx context.Context, r domain.IngestRun) error
}
