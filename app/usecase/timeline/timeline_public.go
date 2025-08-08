package timeline

import (
	"context"
	"yatter-backend-go/app/usecase/query"
)

type GetPublicTimelineUseCase interface {
	GetPublicTimeline(ctx context.Context) (*[]query.GetPublicTimelineResult, error)
}

var _ GetPublicTimelineUseCase = (*GetPublicTimelineUseCaseImpl)(nil)

type GetPublicTimelineUseCaseImpl struct {
	timelineQueryService query.TimelineQueryService
}

func NewGetPublicTimelineUseCase(
	timelineQueryService query.TimelineQueryService,
) *GetPublicTimelineUseCaseImpl {
	return &GetPublicTimelineUseCaseImpl{
		timelineQueryService: timelineQueryService,
	}
}
func (tc *GetPublicTimelineUseCaseImpl) GetPublicTimeline(ctx context.Context) (*[]query.GetPublicTimelineResult, error) {

	//タイムラインを全て取得
	timeline, err := tc.timelineQueryService.GetPublicTimeline(ctx)
	if err != nil {
		return nil, err
	}

	var publicTimelineResult []query.GetPublicTimelineResult

	for _, value := range timeline {
		publicTimelineResult = append(publicTimelineResult, query.GetPublicTimelineResult{
			Yweet: &value.Yweet,
			User:  &value.User,
		},
		)
	}
	return &publicTimelineResult, nil

}
