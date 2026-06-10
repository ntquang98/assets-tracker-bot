package source

import (
	"context"

	"assets-tracker/internal/domain"
)

type Fetcher interface {
	Code() string
	Fetch(ctx context.Context) ([]domain.Quote, error)
}
