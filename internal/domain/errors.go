package domain

import (
	"errors"
)

var (
	ErrEmptyText = errors.New("Text can't be empty")
	ErrSymbolNotSupported = errors.New("One of symbols is not supported")
)
