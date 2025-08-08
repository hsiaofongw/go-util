package main

import (
	"net/http"

	"example.com/goecho/pkg/comment"
	"example.com/goecho/pkg/guard"
	"github.com/go-playground/validator/v10"
)

// use a single instance of Validate, it caches struct info
var validate *validator.Validate

func main() {
	validate = validator.New(validator.WithRequiredStructEnabled())

	commentManager := comment.NewCommentManager()
	commentHandler := comment.NewCommentHandler(commentManager, validate)
	http.Handle("/comment", guard.NewAdminGuard(commentHandler))

	http.ListenAndServe(":8083", nil)
}
