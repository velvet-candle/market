package domain

import (
	"fmt"
	"regexp"
	"strings"
)

// Symbol là mã chứng khoán Mỹ, ví dụ AAPL, BRK.B.
type Symbol string

var symbolRe = regexp.MustCompile(`^[A-Z][A-Z0-9.\-]{0,9}$`)

func NewSymbol(s string) (Symbol, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !symbolRe.MatchString(s) {
		return "", fmt.Errorf("%w: symbol %q", ErrInvalidInput, s)
	}
	return Symbol(s), nil
}

func (s Symbol) String() string { return string(s) }

// Timeframe là độ dài một nến. Hiện chỉ có nến ngày.
type Timeframe string

const Day Timeframe = "1d"

func NewTimeframe(s string) (Timeframe, error) {
	switch Timeframe(s) {
	case "":
		return Day, nil
	case Day:
		return Day, nil
	}
	return "", fmt.Errorf("%w: timeframe %q", ErrInvalidInput, s)
}

func (t Timeframe) String() string { return string(t) }
