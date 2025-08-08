package yweet

import (
	"time"
	"yatter-backend-go/app/usecase/query"
)

type PostYweetResponse struct {
	ID        uint64    `json:"id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	User      UserInfo  `json:"user"`
}

type GetSingleYweetResponse struct {
	ID        uint64    `json:"id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	User      UserInfo  `json:"user"`
}

type UserInfo struct {
	ID             uint64    `json:"id"`
	Username       string    `json:"username"`
	DisplayName    string    `json:"display_name"`
	CreatedAt      time.Time `json:"created_at"`
	FollowersCount uint64    `json:"followers_count"`
	FollowingCount uint64    `json:"following_count"`
	Note           string    `json:"note"`
	Avatar         string    `json:"avatar"`
	Header         string    `json:"header"`
}

func toPostYweetResponse(result *query.PostYweetResult) *PostYweetResponse {
	return &PostYweetResponse{
		ID:        result.Yweet.ID,
		Content:   result.Yweet.Content,
		CreatedAt: result.Yweet.CreatedAt,
		User: UserInfo{
			ID:             result.User.ID,
			Username:       result.User.Username,
			DisplayName:    result.User.DisplayName,
			CreatedAt:      result.User.CreatedAt,
			FollowersCount: result.User.FollowersCount,
			FollowingCount: result.User.FollowingCount,
			Note:           result.User.Note,
			Avatar:         result.User.Avatar,
			Header:         result.User.Header,
		},
	}
}

func toGetSingleYweetResponse(result *query.GetSingleYweetResult) *GetSingleYweetResponse {
	return &GetSingleYweetResponse{
		ID:        result.Yweet.ID,
		Content:   result.Yweet.Content,
		CreatedAt: result.Yweet.CreatedAt,
		User: UserInfo{
			ID:             result.User.ID,
			Username:       result.User.Username,
			DisplayName:    result.User.DisplayName,
			CreatedAt:      result.User.CreatedAt,
			FollowersCount: result.User.FollowersCount,
			FollowingCount: result.User.FollowingCount,
			Note:           result.User.Note,
			Avatar:         result.User.Avatar,
			Header:         result.User.Header,
		},
	}
}
