package timeline

import (
	"time"
	"yatter-backend-go/app/usecase/query"
)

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

type publicTimelineResponse struct {
	ID        uint64    `json:"id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	User      *UserInfo `json:"user"`
}

func toGetTimelineResponse(result *[]query.GetPublicTimelineResult) *[]publicTimelineResponse {
	var publicTimeline []publicTimelineResponse
	for _, value := range *result {
		publicTimeline = append(publicTimeline, publicTimelineResponse{
			ID:        value.Yweet.ID,
			Content:   value.Yweet.Content,
			CreatedAt: value.Yweet.CreatedAt,
			User: &UserInfo{
				ID:             value.User.ID,
				Username:       value.User.Username,
				DisplayName:    value.User.DisplayName,
				CreatedAt:      value.User.CreatedAt,
				FollowersCount: value.User.FollowersCount,
				FollowingCount: value.User.FollowingCount,
				Note:           value.User.Note,
				Avatar:         value.User.Avatar,
				Header:         value.User.Header,
			},
		})
	}
	return &publicTimeline
}
