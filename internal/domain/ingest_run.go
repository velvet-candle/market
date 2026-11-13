package domain

import "time"

type IngestStatus string

const (
	IngestOK    IngestStatus = "ok"
	IngestError IngestStatus = "error"
)

// IngestRun ghi lại một lần nạp nến: nguồn nào, mã nào, khoảng ngày nào, kết quả ra sao.
type IngestRun struct {
	Source     string
	Symbol     Symbol
	Timeframe  Timeframe
	From, To   time.Time // khoảng ngày đã xin, tính cả hai đầu
	StartedAt  time.Time
	FinishedAt time.Time
	Status     IngestStatus
	Rows       int    // số nến đã upsert
	Skipped    int    // số nến nguồn trả về nhưng sai luật, bị bỏ
	Error      string // rỗng nếu ok
}
