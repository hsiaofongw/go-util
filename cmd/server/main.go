package main

import (
	"net/http"

	"example.com/goecho/pkg/comment"
)

func main() {
	commentManager := comment.NewCommentManager()
	commentHandler := comment.NewCommentHandler(commentManager)
	http.HandleFunc("/comment", commentHandler.HandleComment)

	http.ListenAndServe(":8083", nil)
}
