// Package view: struct phẳng trả về từ query. Không import gì trong project.
package view

import "time"

type Candle struct {
	Time                   time.Time
	Open, High, Low, Close float64
	Volume                 float64
}

type Series struct {
	Symbol    string
	Timeframe string
	Count     int64
	First     time.Time
	Last      time.Time
}
