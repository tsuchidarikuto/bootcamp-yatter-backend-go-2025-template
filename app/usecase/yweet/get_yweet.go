package yweet

import (
	"context"
	"strconv"
	"yatter-backend-go/app/usecase/query"
)

type GetSingleYweetByYweetIdUseCase interface {
	GetSingleYweetByYweetId(ctx context.Context, yweetId string) (*query.GetSingleYweetResult, error)
}

var _ GetSingleYweetByYweetIdUseCase = (*GetSingleYweetByYweetIdUseCaseImple)(nil)

type GetSingleYweetByYweetIdUseCaseImple struct {
	userQueryService  query.UserQueryService
	yweetQueryService query.YweetQueryService
}

func NewGetSingleYweetByYweetIdUseCase(
	userQueryService query.UserQueryService,
	yweetQueryService query.YweetQueryService,
) *GetSingleYweetByYweetIdUseCaseImple {
	return &GetSingleYweetByYweetIdUseCaseImple{
		userQueryService:  userQueryService,
		yweetQueryService: yweetQueryService,
	}
}
func (yc *GetSingleYweetByYweetIdUseCaseImple) GetSingleYweetByYweetId(ctx context.Context, yweetID string) (*query.GetSingleYweetResult, error) {

	yweetID_uint, err := strconv.ParseUint(yweetID, 10, 64)
	if err != nil {
		return nil, err
	}
	//Yweetの特定
	yweet, err := yc.yweetQueryService.FindYweetByYweetId(ctx, yweetID_uint)

	if err != nil {
		return nil, err
	}
	//ユーザの特定
	user, err := yc.userQueryService.FindUserByUserId(ctx, yweet.UserID)
	if err != nil {
		return nil, err
	}

	return &query.GetSingleYweetResult{
		Yweet: &query.YweetDTO{
			ID:        yweet.ID,
			UserID:    yweet.UserID,
			Content:   yweet.Content,
			CreatedAt: yweet.CreatedAt,
		},
		User: user,
	}, nil
}
