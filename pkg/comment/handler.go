package comment

import (
	"encoding/json"
	"net/http"

	"example.com/goecho/pkg/util"
)

type CommentHandler struct {
	commentManager *CommentManager
}

func NewCommentHandler(commentManager *CommentManager) *CommentHandler {
	return &CommentHandler{commentManager: commentManager}
}

const defaultLimit = 10

func (h *CommentHandler) HandleComment(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		payload := new(CommentCreatePayload)
		if err := json.NewDecoder(r.Body).Decode(payload); err != nil {
			util.RespondError(w, err.Error(), http.StatusBadRequest)
			return
		}

		comment, err := h.commentManager.CreateComment(payload)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		util.RespondSuccess(w, comment)
	} else if r.Method == http.MethodGet {
		topicId := r.URL.Query().Get("topicId")
		offset := util.GetNum(r.URL.Query().Get("offset"))
		limit := util.GetNum(r.URL.Query().Get("limit"))

		payload := new(CommentListPayload)
		payload.TopicID = topicId
		payload.Offset = 0
		payload.Limit = defaultLimit
		if offset != nil {
			payload.Offset = *offset
		}
		if limit != nil {
			payload.Limit = *limit
		}

		comments, err := h.commentManager.ListComments(payload)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		util.RespondSuccess(w, comments)
	} else {
		util.RespondError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
