package port

import (
	"context"
	"time"

	"top1logic/market/internal/domain"
)

type IngestStatus string

const (
	IngestOK    IngestStatus = "ok"
	IngestError IngestStatus = "error"
)

// IngestMode: vì sao lượt nạp chọn khoảng ngày đó.
type IngestMode string

const (
	IngestBackfill    IngestMode = "backfill"    // chưa có nến, nạp toàn bộ lịch sử
	IngestFull        IngestMode = "full"        // nạp lại toàn bộ định kỳ (giá adjusted đổi sau chia tách)
	IngestIncremental IngestMode = "incremental" // từ nến cuối lùi lại vài ngày
	IngestManual      IngestMode = "manual"      // khoảng ngày do người gọi chỉ định
)

// IngestRun: nhật ký vận hành của một lần nạp nến (không phải khái niệm nghiệp vụ, không có luật).
// Chỉ command IngestCandles tạo ra, chỉ IngestRunRepository lưu.
type IngestRun struct {
	Source     string
	Symbol     domain.Symbol
	Timeframe  domain.Timeframe
	Mode       IngestMode
	From, To   time.Time // khoảng ngày đã xin, tính cả hai đầu
	StartedAt  time.Time
	FinishedAt time.Time
	Status     IngestStatus
	Rows       int    // số nến đã upsert
	Skipped    int    // số nến nguồn trả về nhưng sai luật, bị bỏ
	Error      string // rỗng nếu ok
}

type IngestRunRepository interface {
	SaveIngestRun(ctx context.Context, r IngestRun) error
	// LastSuccessfulRun: thời điểm kết thúc lần nạp ok gần nhất thuộc một trong các mode; ok=false nếu chưa có.
	LastSuccessfulRun(ctx context.Context, sym domain.Symbol, tf domain.Timeframe, modes ...IngestMode) (finishedAt time.Time, ok bool, err error)
}
