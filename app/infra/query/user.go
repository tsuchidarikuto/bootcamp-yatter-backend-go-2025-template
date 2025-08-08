package query

import (
	"context"
	"yatter-backend-go/app/usecase/query"

	"github.com/jmoiron/sqlx"
)

var _ query.UserQueryService = (*UserQueryServiceImpl)(nil)

type UserQueryServiceImpl struct {
	db *sqlx.DB
}

func NewUserQueryService(db *sqlx.DB) *UserQueryServiceImpl {
	return &UserQueryServiceImpl{db: db}
}

func (u *UserQueryServiceImpl) FindUserByUsername(
	ctx context.Context,
	username string,
) (*query.UserDTO, error) {
	var userDTO query.UserDTO

	err := u.db.GetContext(ctx, &userDTO,
		`SELECT * FROM User WHERE username = ?`,
		username,
	)

	if err != nil {
		return nil, err
	}

	return &userDTO, nil
}

func (u *UserQueryServiceImpl) FindUserByUserId(
	ctx context.Context,
	user_id uint64,
) (*query.UserDTO, error) {
	var userDTO query.UserDTO

	err := u.db.GetContext(ctx, &userDTO,
		`SELECT * FROM User WHERE id = ?`,
		user_id,
	)

	if err != nil {
		return nil, err
	}

	return &userDTO, nil
}
