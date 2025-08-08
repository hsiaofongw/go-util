package comment

import (
	"encoding/json"
	"net/http"

	"example.com/goecho/pkg/util"
	"github.com/go-playground/validator/v10"
)

type CommentHandler struct {
	commentManager *CommentManager
	validate       *validator.Validate
}

func NewCommentHandler(commentManager *CommentManager, validate *validator.Validate) *CommentHandler {
	return &CommentHandler{commentManager: commentManager, validate: validate}
}

const defaultLimit = 10

type commentExcerpt struct {
	Id          string      `json:"id"`
	TopicId     string      `json:"topic_id"`
	Content     string      `json:"content"`
	Author      string      `json:"author"`
	Avatar      string      `json:"avatar"`
	RedirectUrl string      `json:"redirect_url"`
	CreatedAt   int64       `json:"created_at"`
	Type        CommentType `json:"type"`
}

func (h *CommentHandler) HandleComment(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		payload := new(CommentCreatePayload)
		if err := json.NewDecoder(r.Body).Decode(payload); err != nil {
			util.RespondError(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			util.RespondError(w, err.Error(), http.StatusBadRequest)
			return
		}

		comment, err := h.commentManager.CreateComment(payload)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		respose := struct {
			Id string `json:"comment_id"`
		}{
			Id: comment.ID,
		}

		util.RespondSuccess(w, respose)
	} else if r.Method == http.MethodGet {
		topicId := r.URL.Query().Get("topicid")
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

		commentExcerpts := make([]commentExcerpt, 0)
		for _, comment := range comments {
			commentExcerpts = append(commentExcerpts, commentExcerpt{
				Id:          comment.ID,
				TopicId:     comment.TopicID,
				Content:     comment.Content,
				Author:      comment.Author,
				Avatar:      "",
				RedirectUrl: "",
				CreatedAt:   comment.CreatedAt,
				Type:        comment.Type,
			})
		}

		util.RespondSuccess(w, commentExcerpts)
	} else if r.Method == http.MethodDelete {
		commentId := r.URL.Query().Get("commentid")
		if commentId == "" {
			util.RespondError(w, "commentid is required", http.StatusBadRequest)
			return
		}

		payload := new(CommentDeletePayload)
		payload.ID = commentId

		err := h.commentManager.DeleteComment(payload)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		util.RespondSuccess(w, nil)
	} else {
		util.RespondError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
