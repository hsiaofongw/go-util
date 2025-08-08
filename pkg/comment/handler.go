package comment

import (
	"encoding/json"
	"net/http"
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
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		comment, err := h.commentManager.CreateComment(payload)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(comment)
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
