package main

import (
	"net/http"

	"example.com/goecho/pkg/comment"
	"example.com/goecho/pkg/session"
)

func main() {
	// Initialize session manager
	sessionManager := session.NewSessionManager()
	defer sessionManager.Close()

	commentManager := comment.NewCommentManager()
	commentHandler := comment.NewCommentHandler(commentManager)
	http.HandleFunc("/comment", commentHandler.HandleComment)

	http.ListenAndServe(":8082", nil)
}
