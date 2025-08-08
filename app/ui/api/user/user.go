package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/user"
	"yatter-backend-go/pkg/errors"

	"github.com/go-chi/chi/v5"
)

// テストしやすいように、ハンドラーのインターフェースを定義
type Handler interface {
	SignUp(w http.ResponseWriter, r *http.Request)
	FindUserByUsername(w http.ResponseWriter, r *http.Request)
}

func NewUserHandler(
	userCreateUseCase user.SignUpUseCase,
	findUserByUsernameUsecase user.FindUserByUsernameUseCase,

) Handler {
	return &userHandlerImpl{
		userCreateUseCase:         userCreateUseCase,
		findUserByUsernameUsecase: findUserByUsernameUsecase,
	}
}

var _ Handler = (*userHandlerImpl)(nil)

// userHandler はユーザー関連の API を管理
type userHandlerImpl struct {
	userCreateUseCase         user.SignUpUseCase
	findUserByUsernameUsecase user.FindUserByUsernameUseCase
}

// SignUpUser: ユーザー新規登録
func (h *userHandlerImpl) SignUp(w http.ResponseWriter, r *http.Request) {
	// リクエストをデコード
	var req PostUsersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ui_errors.Handle(w, errors.ErrBadRequest)
		return
	}

	ctx := r.Context()

	// 新規登録ユースケースを呼び出し
	signedUpUser, err := h.userCreateUseCase.SignUp(ctx, req.Username, req.Password)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// レスポンスに変換
	resp := toPostUsersResponse(signedUpUser)

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

// FindUserByUsername ユーザ一取得
func (h *userHandlerImpl) FindUserByUsername(w http.ResponseWriter, r *http.Request) {
	// リクエストをデコード
	username := chi.URLParam(r, "username")

	ctx := r.Context()
	// ユーザ検索ユースケースを呼び出し
	fetchedUser, err := h.findUserByUsernameUsecase.FindUserByUsername(ctx, username)

	if err != nil {
		ui_errors.Handle(w, err)
		return
	}
	// レスポンスに変換
	resp := toGetUsersResponse(fetchedUser)

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}
