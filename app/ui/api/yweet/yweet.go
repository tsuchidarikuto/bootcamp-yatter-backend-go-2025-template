package yweet

import (
	"encoding/json"
	"fmt"
	"net/http"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/yweet"
	"yatter-backend-go/pkg/errors"

	"github.com/go-chi/chi/v5"
)

// テストしやすいように、ハンドラーのインターフェースを定義
type Handler interface {
	PostYweet(w http.ResponseWriter, r *http.Request)
	GetSingleYweetByYweetId(w http.ResponseWriter, r *http.Request)
}

func NewYweetHandler(
	postYweetUseCase yweet.PostYweetUseCase,
	getSingleYweetByYweetIdUsecase yweet.GetSingleYweetByYweetIdUseCase,
) Handler {
	return &yweetHandlerImpl{
		postYweetUseCase:               postYweetUseCase,
		getSingleYweetByYweetIdUseCase: getSingleYweetByYweetIdUsecase,
	}
}

var _ Handler = (*yweetHandlerImpl)(nil)

type yweetHandlerImpl struct {
	postYweetUseCase               yweet.PostYweetUseCase
	getSingleYweetByYweetIdUseCase yweet.GetSingleYweetByYweetIdUseCase
}

func (h *yweetHandlerImpl) PostYweet(w http.ResponseWriter, r *http.Request) {
	//リクエストをデコード
	var req PostYweetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ui_errors.Handle(w, errors.ErrBadRequest)
		return
	}

	ctx := r.Context()

	//ヘッダからusernameを取り出す
	username := r.Header.Get("Authentication")

	// 新規登録ユースケースを呼び出し
	result, err := h.postYweetUseCase.PostYweet(ctx, username, req.Content)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// レスポンスに変換
	resp := toPostYweetResponse(result)
	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

// FindUserByUsername ユーザ一取得
func (h *yweetHandlerImpl) GetSingleYweetByYweetId(w http.ResponseWriter, r *http.Request) {
	// リクエストをデコード
	yweetId := chi.URLParam(r, "id")

	ctx := r.Context()
	// ユーザ検索ユースケースを呼び出し
	result, err := h.getSingleYweetByYweetIdUseCase.GetSingleYweetByYweetId(ctx, yweetId)

	if err != nil {
		ui_errors.Handle(w, err)
		return
	}
	// レスポンスに変換
	resp := toGetSingleYweetResponse(result)

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}
