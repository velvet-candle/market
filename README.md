# market

Service dữ liệu thị trường của top1logic. Hai binary, dùng chung database `market`:

| Binary | Vai trò | Trạng thái |
|---|---|---|
| `cmd/market` | REST API đọc nến (Gin), chạy migration lúc khởi động | Chạy được |
| `cmd/ingest` | Worker kéo nến từ Massive, kiểm luật, upsert vào DB | Placeholder |

Contract HTTP nằm ở repo `api/` (`api/market/openapi.yaml`). Kiến trúc chung: `../docs/architecture.md`.

## Nghiệp vụ

- **Nến OHLCV** (`domain.Candle`): open, high, low, close, volume của một mã trong một khung thời gian. Luật: high cao nhất, low thấp nhất, giá dương, volume không âm.
- **Symbol**: mã cổ phiếu Mỹ (`AAPL`, `BRK.B`), tự viết hoa.
- **Timeframe**: hiện chỉ `1d` (nến ngày).
- Một nến duy nhất theo `(symbol, timeframe, ts)`, nên ingest chạy lại không sinh trùng.

## API

| Method | Path | Mô tả |
|---|---|---|
| GET | `/health` | Kiểm tra sống |
| GET | `/v1/series` | Các chuỗi nến đang có: mã, timeframe, số nến, nến đầu/cuối |
| GET | `/v1/candles?symbol=&timeframe=&from=&to=&limit=` | N nến gần nhất trong khoảng (mặc định 300, tối đa 5000), tăng dần theo thời gian |
| GET | `/docs` | Swagger UI |
| GET | `/openapi.json` | Spec đang phục vụ |

Input sai trả `400 {"error": "..."}`.

## Cấu trúc

```
cmd/<bin>/main.go           vòng đời: config → logging → wireApp → New + Run từng server → tắt êm
cmd/<bin>/wire.go           composition root: adapter out → app.New(Deps), không biết http/grpc
internal/
  domain/                   Symbol, Timeframe, Candle + luật, chỉ dùng thư viện chuẩn
  app/
    app.go                  App{ Commands; Queries }
    command/                use case ghi (bước ingest)
    query/                  GetCandles, ListSeries → trả view
    port/                   CandleReadModel (interface chiều ra)
    view/                   struct phẳng phía đọc
  adapter/
    in/http/                router.go (lắp ráp: middleware + mount route), handler/ (mỗi resource
                            một file), convert/ (contract ↔ app), middleware/, docs/ (Swagger UI)
    in/scheduler/           (bước ingest) cron → command
    out/postgres/           migrations/ (goose, nhúng), queries/ (SQL) → sqlc/ (code sinh),
                            convert/ (port/app ↔ sqlc), *_read_model.go / *_repo.go
    out/provider/massive/   (bước ingest) client Massive
  platform/                 config (env), logging, database (pgx pool), httpserver (New + Run)
```

Thêm gRPC: viết `adapter/in/grpc`, `platform/grpcserver`, thêm `config.GRPC`, rồi trong `cmd/market/main.go` tạo `grpcserver.New(...)` và thêm một `g.Go(grpcSrv.Run)`.

Chuyển đổi dữ liệu nằm trong `convert/` của chính adapter đó: `http/convert` (contract ↔ app), `postgres/convert` (sqlc ↔ app). Handler và repo chỉ gọi convert. Tên hàm theo type của app: `To<AppType>` (adapter → app), `From<AppType>` (app → adapter), ví dụ `http/convert.ToGetCandlesQuery`, `FromCandleViews`; `postgres/convert.FromCandleFilter`, `ToCandleViews`.

Import một chiều: `adapter` → `app` → `domain`. Code sinh (oapigen, sqlc) chỉ dùng trong `adapter/`.

### Luồng đọc `GET /v1/candles`

```
Gin → oapigen parse params → adapter/in/http.Handler.GetCandles
  → app/query.GetCandlesHandler (kiểm symbol, timeframe, from/to, limit)
  → port.CandleReadModel → adapter/out/postgres.Store.ListCandles → sqlc → Postgres
  ← view.Candle ← map sang server.Candle (JSON)
```

## Chạy

Từ thư mục workspace `top1logic/`:

```bash
cp market/.env.example market/.env   # điền MASSIVE_API_KEY cho ingest
make db                              # Postgres trong compose
make market                          # http://localhost:8081/docs
```

Hoặc chạy cả trong Docker: `docker compose up -d --build db market`.

## Cấu hình (env)

| Biến | Mặc định | Ghi chú |
|---|---|---|
| `DATABASE_URL` | (bắt buộc) | DB `market`, user `market` |
| `DB_MAX_CONNS` | `10` | |
| `PORT` | `8080` | `.env.example` đặt 8081 cho go run |
| `HTTP_SHUTDOWN_TIMEOUT` | `10s` | |
| `LOG_LEVEL` / `LOG_FORMAT` | `info` / `text` | `json` khi cần |
| `MASSIVE_API_KEY` | | Chỉ ingest dùng |

## Sinh code

```bash
make gen        # từ workspace: oapigen (api/) + sqlc (market/)
```

Sửa SQL ở `internal/adapter/out/postgres/queries/`, migration mới ở `migrations/` (`0000N_ten.sql`, có `-- +goose Up/Down`).

## Test

```bash
go test ./...
```

Dependency chọn bản chạy được với Go 1.22 (image `golang:1.22`). Khi thêm thư viện dùng `GOTOOLCHAIN=local go get ...` để chặn bản đòi Go mới hơn.
