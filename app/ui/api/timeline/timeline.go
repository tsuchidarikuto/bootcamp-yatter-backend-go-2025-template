package timeline

import (
	"encoding/json"
	"fmt"
	"net/http"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/timeline"
	"yatter-backend-go/pkg/errors"
)

// テストしやすいように、ハンドラーのインターフェースを定義
type Handler interface {
	GetPublicTimeline(w http.ResponseWriter, r *http.Request)
}

func NewPublicTimelineHandler(
	getPublicTimelineUseCase timeline.GetPublicTimelineUseCase,
) Handler {
	return &publicTimelineHandlerImpl{
		getPublicTimelineUseCase: getPublicTimelineUseCase,
	}
}

var _ Handler = (*publicTimelineHandlerImpl)(nil)

type publicTimelineHandlerImpl struct {
	getPublicTimelineUseCase timeline.GetPublicTimelineUseCase
}

func (t *publicTimelineHandlerImpl) GetPublicTimeline(w http.ResponseWriter, r *http.Request) {
	//リクエストをデコード
	
	


	ctx := r.Context()

	// 新規登録ユースケースを呼び出し
	result, err := t.getPublicTimelineUseCase.GetPublicTimeline(ctx)

	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// レスポンスに変換
	resp := toGetTimelineResponse(result)
	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}
