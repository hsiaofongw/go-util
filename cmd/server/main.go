package main

import (
	"net/http"

	"example.com/goecho/pkg/auth"
	"example.com/goecho/pkg/comment"
	"example.com/goecho/pkg/consts"
	"example.com/goecho/pkg/guard"
	"example.com/goecho/pkg/signhelper"
	"github.com/go-playground/validator/v10"
)

// use a single instance of Validate, it caches struct info
var validate *validator.Validate

const adminUsername = "admin"
const adminPassword = "123456"
const adminSecret = "secret"

func main() {
	validate = validator.New(validator.WithRequiredStructEnabled())
	signer := signhelper.NewSigner([]byte(adminSecret))

	commentManager := comment.NewCommentManager()
	var commentHandler http.Handler
	commentHandler = comment.NewCommentHandler(commentManager, validate)
	commentHandler = guard.NewAdminGuard(commentHandler, adminUsername)
	commentHandler = guard.NewSessionExtractHandler(commentHandler, signer)

	http.Handle("/comment", commentHandler)
	accountsManager := auth.NewAccountsManager([]auth.Account{
		{Username: adminUsername, Password: adminPassword},
	})

	http.Handle("/auth/basic", auth.NewBasicAuthHandler(accountsManager, signer, consts.CookieKeyToken))
	http.Handle("/auth/whoami", guard.NewSessionExtractHandler(auth.NewWhoamiHandler(), signer))

	http.ListenAndServe(":8083", nil)
}
