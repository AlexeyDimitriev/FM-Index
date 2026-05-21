package application

import (
	"fm-index/internal/domain"
	"fm-index/internal/infrastructure"
)

func NewFMIndex(text string) (domain.FMIndex, error) {
	return infrastructure.NewFMIndexImpl(text)
}
