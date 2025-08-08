package main

import (
	"net/http"

	"example.com/goecho/pkg/auth"
	"example.com/goecho/pkg/comment"
	"example.com/goecho/pkg/guard"
	"example.com/goecho/pkg/signhelper"
	"example.com/goecho/pkg/util"
	"github.com/go-playground/validator/v10"
)

// use a single instance of Validate, it caches struct info
var validate *validator.Validate

const adminUsername = "admin"
const adminPassword = "123456"
const adminSecret = "secret"

func main() {
	validate = validator.New(validator.WithRequiredStructEnabled())

	commentManager := comment.NewCommentManager()
	var commentHandler http.Handler
	commentHandler = comment.NewCommentHandler(commentManager, validate)
	commentHandler = guard.NewAdminGuard(commentHandler, adminUsername)
	commentHandler = guard.NewSessionExtractHandler(commentHandler, signhelper.NewSigner([]byte(adminSecret)))

	http.Handle("/comment", commentHandler)
	accountsManager := auth.NewAccountsManager([]auth.Account{
		{Username: adminUsername, Password: adminPassword},
	})
	signer := signhelper.NewSigner([]byte(adminSecret))
	http.Handle("/auth/basic", auth.NewBasicAuthHandler(accountsManager, signer))
	http.Handle("/auth/whoami", guard.NewSessionExtractHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		util.RespondSuccess(w, map[string]string{
			"username": r.Context().Value(guard.ContextKey(auth.ClaimKeyUsername)).(string),
		})
	}), signer))

	http.ListenAndServe(":8083", nil)
}
