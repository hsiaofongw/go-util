package main

import (
	"net/http"

	"example.com/goecho/pkg/auth"
	"example.com/goecho/pkg/comment"
	"example.com/goecho/pkg/consts"
	"example.com/goecho/pkg/guard"
	"example.com/goecho/pkg/redirect"
	"example.com/goecho/pkg/signhelper"
	"example.com/goecho/pkg/util"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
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
var validHostPorts []string

var githubScopes []string

func main() {
	githubScopes = []string{"read:user", "user:email"}
	validOrigins = []string{"http://127.0.0.1:8083", "http://localhost:8083"}
	validHostPorts = []string{"127.0.0.1:8083", "localhost:8083"}

	validate = validator.New(validator.WithRequiredStructEnabled())
	signer := signhelper.NewSigner([]byte(adminSecret))
	doSetCookie := func(w http.ResponseWriter, r *http.Request, claims jwt.MapClaims) error {
		token, err := signer.SignWithClaims(claims)
		if err != nil {
			return err
		}
		http.SetCookie(w, &http.Cookie{
			Name:  consts.CookieKeyToken,
			Value: token,
			Path:  "/",
		})
		return nil
	}

	commentManager := comment.NewCommentManager()
	var commentHandler http.Handler
	commentHandler = comment.NewCommentHandler(commentManager, validate)
	commentHandler = guard.NewAdminGuard(commentHandler, adminUsername)
	commentHandler = guard.NewSessionExtractHandler(commentHandler, signer, consts.CookieKeyToken)

	http.Handle("/comment", commentHandler)
	accountsManager := auth.NewAccountsManager([]auth.Account{
		{Username: adminUsername, Password: adminPassword},
	})

	var whoAmIHandler http.Handler
	whoAmIHandler = guard.NewSessionExtractHandler(auth.NewWhoamiHandler(), signer, consts.CookieKeyToken)
	http.Handle("/auth/whoami", whoAmIHandler)

	var basicAuthHandler http.Handler
	basicAuthHandler = whoAmIHandler
	redirExtractor := func(r *http.Request) *string {
		redir := r.URL.Query().Get("redir")
		if redir == "" {
			return nil
		}

		return &redir
	}

	redirConf := redirect.RedirectHandlerConfiguration{
		GetValidRedirectURL: util.RedirectURLCheck(validOrigins, validHostPorts, redirExtractor),
	}
	basicAuthHandler = redirect.NewRedirectHandler(basicAuthHandler, redirConf)
	basicAuthHandler = auth.NewBasicAuthGuard(basicAuthHandler, auth.BasicAuthGuardConfiguration{
		AccountsManager: accountsManager,
		SetCookie:       doSetCookie,
	})
	http.Handle("/auth/basic", basicAuthHandler)

	var githubLoginHandler http.Handler
	githubLoginHandler = whoAmIHandler
	githubLoginHandler = redirect.NewRedirectHandler(githubLoginHandler, redirConf)
	githubLoginHandler = guard.NewGithubOAuthGuard(githubLoginHandler, guard.GithubOAuthGuardConfiguration{
		ClientID:     githubClientID,
		ClientSecret: githubClientSecret,
		RedirectBase: githubRedirectBase,
		RedirectPath: githubRedirectPath,
		Scopes:       githubScopes,
		SetCookie:    doSetCookie,
		Signer:       signer,
	})
	http.Handle("/auth/oauth/github", githubLoginHandler)

	if err := http.ListenAndServe(":8083", nil); err != nil {
		panic(err)
	}
}
