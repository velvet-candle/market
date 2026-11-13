// Package handler: implement server.StrictServerInterface (sinh từ api/market/openapi.yaml).
// Mỗi resource một file, map contract ↔ app nằm ngay cạnh handler.
package handler

import (
	"top1logic/api/market/oapigen/server"
	"top1logic/market/internal/app"
)

type Handler struct{ app app.App }

var _ server.StrictServerInterface = Handler{}

func New(a app.App) Handler { return Handler{app: a} }
