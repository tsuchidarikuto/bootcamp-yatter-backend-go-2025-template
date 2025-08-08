package yweet

import (
	"time"
	"unicode/utf8"
	"yatter-backend-go/pkg/errors"
)

type Yweet struct {
	id        uint64
	user_id   uint64
	content   string
	createdAt time.Time
}

func ReconstructYweet(id uint64, user_id uint64, content string, createdAt time.Time) (*Yweet, error) {
	yweet := &Yweet{}

	if err := yweet.SetID(id); err != nil {
		return nil, err
	}

	if err := yweet.SetUserId(user_id); err != nil {
		return nil, err
	}

	if err := yweet.SetContent(content); err != nil {
		return nil, err
	}

	if err := yweet.SetCreatedAt(createdAt); err != nil {
		return nil, err
	}

	return yweet, nil
}

func (y *Yweet) SetID(id uint64) error {
	// idは1以上の整数であること
	if !(id >= 1) {
		return errors.ErrInternal.WithDevMessage("id must be more than 0")
	}

	y.id = id
	return nil
}

func (y *Yweet) SetUserId(user_id uint64) error {
	// user_idは1以上の整数であること
	if !(user_id >= 1) {
		return errors.ErrInternal.WithDevMessage("user_id must be more than 0")
	}

	y.user_id = user_id
	return nil
}

func (y *Yweet) SetContent(content string) error {
	// コンテンツは1文字以上であること
	if !(utf8.RuneCountInString(content) >= 1) {
		return errors.ErrInternal.WithDevMessage("content must be more than 1 character")
	}

	// コンテンツは50文字以下であること
	if !(utf8.RuneCountInString(content) <= 50) {
		return errors.ErrInternal.WithDevMessage("content must be less than 50 characters")
	}

	y.content = content
	return nil
}

func (u *Yweet) SetCreatedAt(createdAt time.Time) error {
	// createdAtはYatterサービス開始時以降であること
	yatterLaunchedAt := time.Date(2025, 4, 1, 0, 0, 0, 0, time.FixedZone("Asia/Tokyo", 9*60*60))
	if !createdAt.After(yatterLaunchedAt) {
		return errors.ErrInternal.WithDevMessage("createdAt must be after yatter launched")
	}

	// createdAtは未来の日付でないこと
	if createdAt.After(time.Now()) {
		return errors.ErrInternal.WithDevMessage("createdAt must not be in the future")
	}

	// createdAtのタイムゾーンはJSTであること
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)
	jstCreatedAt := createdAt.In(jst)
	if !createdAt.Equal(jstCreatedAt) {
		return errors.ErrInternal.WithDevMessage("createdAt must be in JST")
	}

	u.createdAt = createdAt

	return nil
}



func (u *Yweet) ID() uint64 {
	return u.id
}

func (u *Yweet) UserId() uint64 {
	return u.user_id
}

func (u *Yweet) Content() string {
	return u.content
}

func (u *Yweet) CreatedAt() time.Time {
	return u.createdAt
}
