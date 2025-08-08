package query

import (
	"context"
	"yatter-backend-go/app/usecase/query"

	"github.com/jmoiron/sqlx"
)

var _ query.YweetQueryService = (*YweetQueryServiceImpl)(nil)

type YweetQueryServiceImpl struct {
	db *sqlx.DB
}

func NewYweetQueryService(db *sqlx.DB) *YweetQueryServiceImpl {
	return &YweetQueryServiceImpl{db: db}
}

func (u *YweetQueryServiceImpl) FindYweetByYweetId(
	ctx context.Context,
	yweet_id uint64,
) (*query.YweetDTO, error) {
	var yweetDTO query.YweetDTO

	err := u.db.GetContext(ctx, &yweetDTO,
		`SELECT * FROM Yweet WHERE id = ?`,
		yweet_id,
	)

	if err != nil {
		return nil, err
	}

	return &yweetDTO, nil
}
