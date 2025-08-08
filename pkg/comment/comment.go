package comment

import (
	"errors"
	"log"
	"sort"
	"time"

	"github.com/google/uuid"
)

type CommentType int

const (
	Text CommentType = iota
	Reaction
)

// CommentExtensionNumber defines the type of comment extension
type CommentExtensionNumber int

const (
	// CommentExtIPAddr represents the remote IP address of the comment author
	CommentExtIPAddr CommentExtensionNumber = iota
	// CommentExtCookie represents the cookie value from the HTTP request header
	CommentExtCookie
	// CommentExtUserAgent represents the User-Agent header value from the HTTP request
	CommentExtUserAgent
	// CommentExtXForwardedFor represents the X-Forwarded-For header value from the HTTP request
	CommentExtXForwardedFor
	// CommentExtReplyCommentID represents the ID of the comment that is being replied to
	CommentExtReplyCommentID
)

// CommentExtension contains additional metadata about a comment
type CommentExtension struct {
	Number CommentExtensionNumber // The type of extension (IP address, cookie, user agent, etc.)
	Value  string                 // The actual value of the extension
}

type Comment struct {
	ID            string             `json:"id"`
	TopicID       string             `json:"topic_id"`
	Content       string             `json:"content"`
	CreatedAt     int64              `json:"created_at"`
	Author        string             `json:"author"`
	AuthorEmail   string             `json:"author_email"`
	AuthorWebsite string             `json:"author_website"`
	Type          CommentType        `json:"type"`
	Extensions    []CommentExtension `json:"extensions"`
}

// CommentRequestType defines the type of comment request
type CommentRequestType int

const (
	CommentCreate CommentRequestType = iota
	CommentList
	CommentDelete
)

// CommentRequest represents a request to the comment manager
type CommentRequest struct {
	Type    CommentRequestType
	Payload interface{}
	RespCh  chan *CommentManagerResponse
}

// CommentManagerResponse represents a response from the comment manager
type CommentManagerResponse struct {
	Error error
	Data  interface{}
}

// CommentManager handles comment management
type CommentManager struct {
	closeCh      chan struct{}
	closed       bool
	commentReqCh chan *CommentRequest
	privateStore map[string]*Comment
}

// CommentCreatePayload contains data for comment creation
type CommentCreatePayload struct {
	TopicID       string             `json:"topic_id" validate:"required"`
	Content       string             `json:"content" validate:"required"`
	Author        string             `json:"author" validate:"required"`
	AuthorEmail   string             `json:"author_email"`
	AuthorWebsite string             `json:"author_website"`
	CommentType   CommentType        `json:"comment_type"`
	Extensions    []CommentExtension `json:"extensions"`
}

type CommentListPayload struct {
	TopicID string `json:"topic_id"`
	Offset  int    `json:"offset"`
	Limit   int    `json:"limit"`
}

// CommentDeletePayload contains data for comment deletion
type CommentDeletePayload struct {
	ID string
}

func (cm *CommentManager) createComment(payload *CommentCreatePayload) *Comment {
	comment := new(Comment)
	comment.ID = uuid.New().String()
	comment.TopicID = payload.TopicID
	comment.Content = payload.Content
	comment.CreatedAt = time.Now().UnixMilli()
	comment.Author = payload.Author
	comment.AuthorEmail = payload.AuthorEmail
	comment.AuthorWebsite = payload.AuthorWebsite
	comment.Type = payload.CommentType
	comment.Extensions = payload.Extensions
	return comment
}

// NewCommentManager creates a new comment manager instance
func NewCommentManager() *CommentManager {
	cm := new(CommentManager)
	cm.closeCh = make(chan struct{})
	cm.commentReqCh = make(chan *CommentRequest)
	cm.closed = false
	cm.privateStore = make(map[string]*Comment)
	go func() {
		for {
			select {
			case <-cm.closeCh:
				log.Println("CommentManager closed")
				return
			case commentReq := <-cm.commentReqCh:
				switch commentReq.Type {
				case CommentCreate:
					if payload, ok := commentReq.Payload.(*CommentCreatePayload); ok {
						comment := cm.createComment(payload)
						cm.privateStore[comment.ID] = comment
						commentReq.RespCh <- &CommentManagerResponse{
							Error: nil,
							Data:  comment,
						}
					} else {
						commentReq.RespCh <- &CommentManagerResponse{
							Error: errors.New("invalid comment create payload"),
							Data:  nil,
						}
					}

				case CommentList:
					if payload, ok := commentReq.Payload.(*CommentListPayload); ok {
						topicComments := make([]*Comment, 0)
						for _, comment := range cm.privateStore {
							if payload.TopicID == "" || comment.TopicID == payload.TopicID {
								topicComments = append(topicComments, comment)
							}
						}

						sortedComments := make([]*Comment, 0)
						sortedComments = append(sortedComments, topicComments...)
						sort.Slice(sortedComments, func(i, j int) bool {
							return sortedComments[i].CreatedAt > sortedComments[j].CreatedAt
						})

						sliceStart := payload.Offset
						sliceEnd := payload.Offset + payload.Limit
						if sliceEnd > len(sortedComments) {
							sliceEnd = len(sortedComments)
						}

						slicedComments := sortedComments[sliceStart:sliceEnd]

						commentReq.RespCh <- &CommentManagerResponse{
							Error: nil,
							Data:  slicedComments,
						}
					} else {
						commentReq.RespCh <- &CommentManagerResponse{
							Error: errors.New("invalid comment list payload"),
							Data:  nil,
						}
					}

				case CommentDelete:
					if payload, ok := commentReq.Payload.(*CommentDeletePayload); ok {
						if cm.privateStore[payload.ID] != nil {
							delete(cm.privateStore, payload.ID)
							commentReq.RespCh <- &CommentManagerResponse{
								Error: nil,
								Data:  nil,
							}
						} else {
							commentReq.RespCh <- &CommentManagerResponse{
								Error: errors.New("comment not found"),
								Data:  nil,
							}
						}
					} else {
						commentReq.RespCh <- &CommentManagerResponse{
							Error: errors.New("invalid comment delete payload"),
							Data:  nil,
						}
					}
				}
			}
		}
	}()

	return cm
}

// CreateComment creates a new comment
func (cm *CommentManager) CreateComment(payload *CommentCreatePayload) (*Comment, error) {
	req := new(CommentRequest)
	req.Payload = payload
	req.RespCh = make(chan *CommentManagerResponse)
	req.Type = CommentCreate

	go func() {
		cm.commentReqCh <- req
	}()

	cmResp := <-req.RespCh
	if cmResp.Error != nil {
		return nil, cmResp.Error
	}

	return cmResp.Data.(*Comment), nil
}

// ListComments lists all comments
func (cm *CommentManager) ListComments(payload *CommentListPayload) ([]*Comment, error) {
	req := new(CommentRequest)
	req.Payload = payload
	req.RespCh = make(chan *CommentManagerResponse)
	req.Type = CommentList

	go func() {
		cm.commentReqCh <- req
	}()

	cmResp := <-req.RespCh
	if cmResp.Error != nil {
		return nil, cmResp.Error
	}

	return cmResp.Data.([]*Comment), nil
}

// DeleteComment deletes a comment
func (cm *CommentManager) DeleteComment(payload *CommentDeletePayload) error {
	req := new(CommentRequest)
	req.Payload = payload
	req.RespCh = make(chan *CommentManagerResponse)
	req.Type = CommentDelete

	go func() {
		cm.commentReqCh <- req
	}()

	cmResp := <-req.RespCh
	if cmResp.Error != nil {
		return cmResp.Error
	}

	return nil
}

// Close closes the comment manager
func (cm *CommentManager) Close() {
	if cm.closed {
		return
	}
	cm.closed = true
	close(cm.closeCh)
}
