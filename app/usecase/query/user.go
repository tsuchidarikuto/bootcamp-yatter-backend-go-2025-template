package query

import "context"

type UserQueryService interface {
	FindUserByUsername(ctx context.Context, username string) (*UserDTO, error)
	FindUserByUserId(ctx context.Context, userId uint64) (*UserDTO,error)
}
