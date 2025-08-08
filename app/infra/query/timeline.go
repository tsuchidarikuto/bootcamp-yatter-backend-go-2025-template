package query

import (
	"context"
	"yatter-backend-go/app/usecase/query"

	"github.com/jmoiron/sqlx"
)

var _ query.TimelineQueryService = (*TimelineQueryServiceImpl)(nil)

type TimelineQueryServiceImpl struct {
	db *sqlx.DB
}

func NewTimelineQueryService(db *sqlx.DB) *TimelineQueryServiceImpl {
	return &TimelineQueryServiceImpl{db: db}
}

func (t *TimelineQueryServiceImpl) GetPublicTimeline(
	ctx context.Context,
) ([]query.PublicTimelineDTO, error) {
	var publicTimelineDTO []query.PublicTimelineDTO

	sqlQuery := `
	SELECT u.id as "u.id", u.username as "u.username", u.display_name as "u.display_name", u.created_at as "u.created_at", u.note as "u.note", u.avatar as "u.avatar", u.header as "u.header", 
	       y.id as "y.id", y.user_id as "y.user_id", y.content as "y.content", y.created_at as "y.created_at"
	FROM Yweet y
	JOIN User u ON u.id = y.user_id
	ORDER BY u.created_at DESC
	`

	err := t.db.SelectContext(ctx, &publicTimelineDTO, sqlQuery)

	if err != nil {
		return nil, err
	}
	return publicTimelineDTO, nil

}
