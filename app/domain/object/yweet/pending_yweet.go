package yweet

import (
	"unicode/utf8"
	"yatter-backend-go/pkg/errors"
)

type PendingYweet struct {
	user_id uint64
	content string
}

// NewPendingYweet で 仮登録ユーザー を新規作成する
// ユーザーを新規登録する場合こちらのファクトリメソッドを使うこと
//
// NOTE:
// bool値でユーザー名の重複を受け取っているのは、ユーザー新規生成時のロジックとして「ユーザー名が重複していたら新規登録できない」という挙動を実現するため
func NewPendingYweet(user_id uint64, content string) (*PendingYweet, error) {
	yweet := &PendingYweet{}

	if err := yweet.SetUserId(user_id); err != nil {
		return nil, err
	}

	if err := yweet.SetContent(content); err != nil {
		return nil, err
	}

	return yweet, nil
}

// 研修用にSetXxxのような形にしたが、同じ目的であるユーザー名のバリデーションコードが重複してしまっている
// （値オブジェクトは複雑 -> SetXxx という形で決まりましたがやっぱり値オブジェクトを使って実装するのが良いかもしれない）

func (y *PendingYweet) SetUserId(user_id uint64) error {

	y.user_id = user_id
	return nil
}

func (y *PendingYweet) SetContent(content string) error {
	// パスワードは1文字以上であること
	if !(utf8.RuneCountInString(content) >= 1) {
		return errors.ErrBadRequest
	}

	y.content = content
	return nil
}

func (y *PendingYweet) UserId() uint64 {
	return y.user_id
}

func (y *PendingYweet) Content() string {
	return y.content
}
