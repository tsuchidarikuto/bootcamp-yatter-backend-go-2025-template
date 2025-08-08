package query

import (
	"context"
)

type YweetQueryService interface {
	FindYweetByYweetId(ctx context.Context, yweet_id uint64) (*YweetDTO, error)
}
