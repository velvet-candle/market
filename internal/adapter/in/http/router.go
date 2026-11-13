// Package http: adapter vào bằng REST. File này chỉ lắp ráp, đọc là thấy toàn bộ API.
//
//	router.go     engine + middleware + mount các nhóm route
//	handler/      handler theo contract, mỗi resource một file (health, candles…)
//	convert/      contract ↔ app (request → query, view → response, lỗi)
//	middleware/   log request, lỗi parse tham số
//	docs/         Swagger UI, /openapi.json
package http

import (
	"github.com/gin-gonic/gin"

	"top1logic/api/market/oapigen/server"
	"top1logic/market/internal/adapter/in/http/docs"
	"top1logic/market/internal/adapter/in/http/handler"
	"top1logic/market/internal/adapter/in/http/middleware"
	"top1logic/market/internal/app"
)

func NewRouter(a app.App) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLog())

	mountDocs(r)
	mountAPI(r, handler.New(a))
	return r
}

// mountDocs: GET /docs, GET /openapi.json
func mountDocs(r gin.IRouter) {
	docs.Register(r)
}

// mountAPI: route theo contract (sinh từ openapi.yaml)
//
//	GET /health
//	GET /v1/series
//	GET /v1/candles
func mountAPI(r gin.IRouter, h handler.Handler) {
	server.RegisterHandlersWithOptions(r,
		server.NewStrictHandler(h, nil),
		server.GinServerOptions{ErrorHandler: middleware.ParamError},
	)
}
