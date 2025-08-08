package yweet

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/query"
	"yatter-backend-go/app/usecase/transactor"
	"yatter-backend-go/pkg/errors"
)

type ImagesRequest []struct {
	ImageUrl    string
	Description string
}

type PostYweetUseCase interface {
	PostYweet(ctx context.Context, username string, content string) (*query.PostYweetResult, error)
}

var _ PostYweetUseCase = (*PostYweetUseCaseImpl)(nil)

type PostYweetUseCaseImpl struct {
	yweetRepo        repository.Yweet
	userQueryService query.UserQueryService
	transactor       transactor.Transactor
}

func NewPostYweetUseCase(
	yweetRepo repository.Yweet,
	userQueryService query.UserQueryService,
	transactor transactor.Transactor,
) *PostYweetUseCaseImpl {
	return &PostYweetUseCaseImpl{
		yweetRepo:        yweetRepo,
		userQueryService: userQueryService,
		transactor:       transactor,
	}

}

func (yc *PostYweetUseCaseImpl) PostYweet(ctx context.Context, username string, content string) (*query.PostYweetResult, error) {
	result, err := yc.transactor.TransactionWithValue(ctx, func(ctx context.Context) (any, error) {
		//usernameからuserを取得
		user, err := yc.userQueryService.FindUserByUsername(ctx, username)
		if err != nil {
			return nil, err
		}

		pendingYweet, err := yweet.NewPendingYweet(user.ID, content)
		if err != nil {
			return nil, err
		}

		yweet, err := yc.yweetRepo.Insert(ctx, pendingYweet)
		if err != nil {
			return nil, err
		}

		return &query.PostYweetResult{
			Yweet: &query.YweetDTO{
				ID:        yweet.ID(),
				UserID:    yweet.UserId(),
				Content:   yweet.Content(),
				CreatedAt: yweet.CreatedAt(),
			},
			User: user,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	postYweetResult, ok := result.(*query.PostYweetResult)
	if !ok {
		return nil, errors.ErrInternal.WithDevMessage("failed to cast result to user.User")
	}

	return postYweetResult, nil
}
