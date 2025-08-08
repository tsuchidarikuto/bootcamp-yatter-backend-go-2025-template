package query

import (
	"context"
)

type TimelineQueryService interface {
	GetPublicTimeline(ctx context.Context) ([]PublicTimelineDTO, error)
}
