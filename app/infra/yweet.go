package infra

import (
	"context"
	"fmt"
	"time"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/infra/transaction"
)

var _ repository.Yweet = (*YweetRepoImpl)(nil)

type YweetRepoImpl struct{}

func NewYweetRepository() *YweetRepoImpl {
	return &YweetRepoImpl{}
}

type insertedYweetDTO struct {
	ID        uint64    `db:"id"`
	UserId    uint64    `db:"user_id"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
}

func (yr *YweetRepoImpl) Insert(ctx context.Context, newPendingYweet *yweet.PendingYweet) (*yweet.Yweet, error) {
	fmt.Println("startinsert")
	tx, err := transaction.FetchTransaction(ctx)
	if err != nil {
		return nil, err
	}

	insertResult, err := tx.ExecContext(
		ctx,
		`INSERT INTO yweet (user_id,content) VALUES (?, ?)`,
		newPendingYweet.UserId(),
		newPendingYweet.Content(),
	)

	if err != nil {
		return nil, err
	}

	yweetID, err := insertResult.LastInsertId()
	if err != nil {
		return nil, err
	}
	var insertedYweetDTO insertedYweetDTO
	err = tx.GetContext(ctx, &insertedYweetDTO, `SELECT id, content, user_id, created_at FROM yweet WHERE id = ?`, yweetID)
	if err != nil {
		// NOTE: インサート済みであるはずなので、 sql.NoRows の場合でもエラーとして返す
		return nil, err
	}

	yweet, err := yweet.ReconstructYweet(uint64(yweetID), insertedYweetDTO.UserId, insertedYweetDTO.Content, insertedYweetDTO.CreatedAt)
	if err != nil {
		return nil, err
	}

	return yweet, nil
}
