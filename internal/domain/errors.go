package domain

import "errors"

// ErrInvalidInput: dữ liệu vào sai luật. Adapter http map sang 400.
var ErrInvalidInput = errors.New("invalid input")
