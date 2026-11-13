package massive

// aggsResponse: body của GET /v2/aggs/ticker/{t}/range/{n}/{span}/{from}/{to}.
type aggsResponse struct {
	Status  string `json:"status"` // OK | DELAYED | ERROR
	Error   string `json:"error"`
	Message string `json:"message"`
	Results []Bar  `json:"results"`
	NextURL string `json:"next_url"`
}

// Bar: một nến theo định dạng của Massive. T là mili giây Unix của lúc mở nến.
type Bar struct {
	T int64   `json:"t"`
	O float64 `json:"o"`
	H float64 `json:"h"`
	L float64 `json:"l"`
	C float64 `json:"c"`
	V float64 `json:"v"`
}
