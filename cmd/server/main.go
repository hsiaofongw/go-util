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

const githubClientID = "Ov23li5n0Zo05jb8xMwn"
const githubClientSecret = "9496c163f18b8de042ad83f7965df0015bf67a23"
const githubRedirectBase = "http://127.0.0.1:8083"
const githubRedirectPath = "/auth/oauth/github/callback"
const githubLoginPathSuffix = "/login/oauth/authorize"

var defaultRedirectURL = "http://localhost:8083/auth/whoami"

var validOrigins []string

var githubScopes []string

func main() {
	githubScopes = []string{"read:user", "user:email"}
	validOrigins = []string{"http://127.0.0.1:8083", "http://localhost:8083"}

	validate = validator.New(validator.WithRequiredStructEnabled())
	signer := signhelper.NewSigner([]byte(adminSecret))

	commentManager := comment.NewCommentManager()
	var commentHandler http.Handler
	commentHandler = comment.NewCommentHandler(commentManager, validate)
	commentHandler = guard.NewAdminGuard(commentHandler, adminUsername)
	commentHandler = guard.NewSessionExtractHandler(commentHandler, signer, consts.CookieKeyToken)

	http.Handle("/comment", commentHandler)
	accountsManager := auth.NewAccountsManager([]auth.Account{
		{Username: adminUsername, Password: adminPassword},
	})

	http.Handle("/auth/whoami", guard.NewSessionExtractHandler(auth.NewWhoamiHandler(), signer, consts.CookieKeyToken))
	http.Handle("/auth/basic", auth.NewBasicAuthHandler(auth.BasicAuthGuardConfiguration{
		AccountsManager: accountsManager,
		Signer:          signer,
		CookieKey:       consts.CookieKeyToken,
		RedirectUrl:     &defaultRedirectURL,
	}))

	if err := http.ListenAndServe(":8083", nil); err != nil {
		panic(err)
	}
}
