package query

import (
	"time"
)

type UserDTO struct {
	ID             uint64    `db:"id"`
	Username       string    `db:"username"`
	DisplayName    string    `db:"display_name"`
	CreatedAt      time.Time `db:"created_at"`
	FollowersCount uint64    `db:"followers_count"`
	FollowingCount uint64    `db:"following_count"`
	Note           string    `db:"note"`
	Avatar         string    `db:"avatar"`
	Header         string    `db:"header"`
	Pass           string    `db:"password_hash"`
}

type YweetDTO struct {
	ID        uint64    `db:"id"`
	UserID    uint64    `db:"user_id"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
}



type PublicTimelineDTO struct {
	Yweet YweetDTO `db:"y"`
	User  UserDTO  `db:"u"`
}

type PostYweetResult struct {
	Yweet *YweetDTO
	User  *UserDTO
}

type GetSingleYweetResult struct {
	Yweet *YweetDTO
	User  *UserDTO
}

type GetPublicTimelineResult struct {
	Yweet *YweetDTO
	User  *UserDTO
}
