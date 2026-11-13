package query

import (
	"context"

	"top1logic/market/internal/app/port"
	"top1logic/market/internal/app/view"
)

type ListSeriesHandler struct{ rm port.CandleReadModel }

func NewListSeriesHandler(rm port.CandleReadModel) ListSeriesHandler {
	return ListSeriesHandler{rm: rm}
}

func (h ListSeriesHandler) Handle(ctx context.Context) ([]view.Series, error) {
	return h.rm.ListSeries(ctx)
}
