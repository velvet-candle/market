package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewCandle(t *testing.T) {
	ts := time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name          string
		o, h, l, c, v float64
		ok            bool
	}{
		{"valid", 10, 12, 9, 11, 100, true},
		{"high below close", 10, 10.5, 9, 11, 100, false},
		{"low above open", 10, 12, 10.5, 11, 100, false},
		{"negative price", -1, 12, 9, 11, 100, false},
		{"negative volume", 10, 12, 9, 11, -1, false},
	}
	for _, tc := range cases {
		_, err := NewCandle("AAPL", Day, ts, tc.o, tc.h, tc.l, tc.c, tc.v)
		if (err == nil) != tc.ok {
			t.Errorf("%s: err=%v", tc.name, err)
		}
		if err != nil && !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: want ErrInvalidInput, got %v", tc.name, err)
		}
	}
}

func TestNewSymbol(t *testing.T) {
	if s, err := NewSymbol(" brk.b "); err != nil || s != "BRK.B" {
		t.Fatalf("got %q %v", s, err)
	}
	if _, err := NewSymbol("AAPL; DROP"); err == nil {
		t.Fatal("want error")
	}
}
