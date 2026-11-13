# market

Service dữ liệu thị trường của top1logic. Hai binary, dùng chung database `market`:

| Binary | Vai trò | Trạng thái |
|---|---|---|
| `cmd/market` | REST API đọc nến (Gin), chạy migration lúc khởi động | Chạy được |
| `cmd/ingest` | Worker kéo nến ngày từ Massive theo lịch, kiểm luật, upsert vào DB | Chạy được |

Contract HTTP nằm ở repo `api/` (`api/market/openapi.yaml`). Kiến trúc chung: `../docs/architecture.md`.

## Nghiệp vụ

- **Nến OHLCV** (`domain.Candle`): open, high, low, close, volume của một mã trong một khung thời gian. Luật: high cao nhất, low thấp nhất, giá dương, volume không âm.
- **Symbol**: mã cổ phiếu Mỹ (`AAPL`, `BRK.B`), tự viết hoa.
- **Timeframe**: hiện chỉ `1d` (nến ngày).
- Một nến duy nhất theo `(symbol, timeframe, ts)`, nên ingest chạy lại không sinh trùng.
- **Ngày giao dịch**: Massive trả nến ngày tại 00:00 giờ New York; lưu thành 00:00 UTC của ngày đó.
- **IngestRun** (`port.IngestRun`, bảng `ingest_runs`): nhật ký vận hành, không phải khái niệm nghiệp vụ nên không nằm ở domain. Mỗi lần nạp một mã ghi lại nguồn, khoảng ngày, ok/error, số nến ghi, số nến bị bỏ vì sai luật.

## Ingest

```
scheduler (mỗi INGEST_INTERVAL, chạy một lượt ngay khi khởi động)
  → command.IngestCandles cho từng mã trong INGEST_SYMBOLS
      chọn khoảng (đến hôm qua: nến ngày chốt sau giờ đóng cửa, gói free không cho lấy hôm nay):
        chưa có nến                                → backfill:    2 năm
        quá INGEST_FULL_REFRESH từ lần đầy đủ ok   → full:        2 năm (giá adjusted đổi cả lịch sử sau chia tách)
        còn lại                                    → incremental: nến cuối lùi INGEST_LOOKBACK_DAYS ngày
      → port.MarketProvider (massive: /v2/aggs, theo next_url, giãn cách 5 req/phút, 429 thì chờ)
        convert.ToCandle → domain.NewCandle (sai luật thì bỏ, đếm Skipped)
      → port.CandleRepository.UpsertCandles (ON CONFLICT, một câu cho cả lô)
      → port.IngestRunRepository.SaveIngestRun (ok hoặc error kèm lý do)
```

Mode của mỗi lượt lưu ở cột `ingest_runs.mode`, nên mốc nạp lại toàn bộ không mất khi restart. Một mã lỗi không làm dừng cả lượt. 5 mã mặc định mất khoảng 1 phút (12 giây mỗi request). `ingest` không chạy migration; trong compose nó chờ `market` healthy.

## API

| Method | Path | Mô tả |
|---|---|---|
| GET | `/health` | Kiểm tra sống |
| GET | `/v1/series?symbols=AAPL,MSFT&timeframe=&limit=&offset=` | Các chuỗi nến đang có: mã, timeframe, số nến, nến đầu/cuối. Lọc theo mã, timeframe; phân trang (mặc định 100, tối đa 1000), sắp theo mã |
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
    command/                IngestCandles (ghi: provider → upsert → ingest_runs)
    query/                  GetCandles, ListSeries → trả view
    port/                   đọc: CandleReadModel; ghi: CandleRepository, IngestRunRepository, MarketProvider
    view/                   struct phẳng phía đọc
  adapter/
    in/http/                router.go (lắp ráp: middleware + mount route), handler/ (mỗi resource
                            một file), convert/ (contract ↔ app), middleware/, docs/ (Swagger UI)
    in/scheduler/           lặp theo interval → command IngestCandles
    out/postgres/           migrations/ (goose, nhúng), queries/ (SQL) → sqlc/ (code sinh),
                            convert/ (port/app ↔ sqlc), *_read_model.go / *_repo.go
    out/provider/massive/   client Massive (MarketProvider), convert/ (bar → domain)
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
make market                          # http://localhost:8081/docs (chạy migration)
make ingest                          # terminal khác, sau khi market đã lên
```

Hoặc chạy cả trong Docker: `docker compose up -d --build db market ingest`. Xem kết quả: `make psql-market` rồi `select * from ingest_runs order by id desc limit 10;`.

## Cấu hình (env)

| Biến | Mặc định | Ghi chú |
|---|---|---|
| `DATABASE_URL` | (bắt buộc) | DB `market`, user `market` |
| `DB_MAX_CONNS` | `10` | |
| `PORT` | `8080` | `.env.example` đặt 8081 cho go run |
| `HTTP_SHUTDOWN_TIMEOUT` | `10s` | |
| `LOG_LEVEL` / `LOG_FORMAT` | `info` / `text` | `json` khi cần |
| `MASSIVE_API_KEY` | (bắt buộc với ingest) | |
| `MASSIVE_BASE_URL` | `https://api.polygon.io` | `api.massive.com` cũng được nếu mạng tới được |
| `MASSIVE_RPM` | `5` | Request mỗi phút (gói free: 5) |
| `MASSIVE_TIMEOUT` / `MASSIVE_RETRY_WAIT` / `MASSIVE_MAX_RETRIES` | `30s` / `60s` / `3` | |
| `INGEST_SYMBOLS` | `AAPL,MSFT,NVDA,GOOGL,AMZN` | Cách nhau dấu phẩy |
| `INGEST_INTERVAL` | `6h` | Giữa hai lượt |
| `INGEST_BACKFILL` | `17520h` | Độ dài lịch sử khi backfill / full (2 năm) |
| `INGEST_LOOKBACK_DAYS` | `5` | Incremental lùi lại để lấp ngày thiếu, sửa muộn |
| `INGEST_FULL_REFRESH` | `168h` | Nạp lại toàn bộ mỗi 7 ngày, `0` = tắt |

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
