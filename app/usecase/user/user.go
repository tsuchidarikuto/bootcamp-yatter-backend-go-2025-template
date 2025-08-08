package user

import (
	"context"
	"yatter-backend-go/app/usecase/query"
)

type FindUserByUsernameUseCase interface {
	FindUserByUsername(ctx context.Context, username string) (*query.UserDTO, error)
}

var _ FindUserByUsernameUseCase = (*FindUserByUsernameUseCaseImple)(nil)

type FindUserByUsernameUseCaseImple struct {
	userQueryService query.UserQueryService
}

func NewFindUserByUsernameUseCase(
	userQueryService query.UserQueryService,
) *FindUserByUsernameUseCaseImple {
	return &FindUserByUsernameUseCaseImple{
		userQueryService: userQueryService,
	}
}

func (uc *FindUserByUsernameUseCaseImple) FindUserByUsername(ctx context.Context, username string) (*query.UserDTO, error) {
	user, err := uc.userQueryService.FindUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return user, nil
}
