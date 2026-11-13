package handler

import (
	"context"
	"errors"
	"log/slog"

	"top1logic/api/market/oapigen/server"
	"top1logic/market/internal/adapter/in/http/convert"
	"top1logic/market/internal/domain"
)

// GET /v1/candles
func (h Handler) GetCandles(ctx context.Context, req server.GetCandlesRequestObject) (server.GetCandlesResponseObject, error) {
	res, err := h.app.Queries.GetCandles.Handle(ctx, convert.ToGetCandlesQuery(req.Params))
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return server.GetCandles400JSONResponse{ErrorJSONResponse: convert.ErrorResponse(err.Error())}, nil
	case err != nil:
		slog.ErrorContext(ctx, "get candles", "err", err)
		return server.GetCandles500JSONResponse(convert.Error(convert.MsgInternal)), nil
	}
	return convert.FromGetCandlesResult(res), nil
}

// GET /v1/series
func (h Handler) ListSeries(ctx context.Context, req server.ListSeriesRequestObject) (server.ListSeriesResponseObject, error) {
	rows, err := h.app.Queries.ListSeries.Handle(ctx, convert.ToListSeriesQuery(req.Params))
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return server.ListSeries400JSONResponse{ErrorJSONResponse: convert.ErrorResponse(err.Error())}, nil
	case err != nil:
		slog.ErrorContext(ctx, "list series", "err", err)
		return server.ListSeries500JSONResponse(convert.Error(convert.MsgInternal)), nil
	}
	return server.ListSeries200JSONResponse{Series: convert.FromSeriesViews(rows)}, nil
}
