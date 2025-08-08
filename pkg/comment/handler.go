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
	} else {
		util.RespondError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
