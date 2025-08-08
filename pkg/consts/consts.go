package consts

type ContextKey string

const (
	ContextKeyUsername    ContextKey = "username"
	ContextKeyGithubID    ContextKey = "github_id"
	ContextKeyGithubName  ContextKey = "github_name"
	ContextKeyGithubEmail ContextKey = "github_email"
)

const (
	ClaimKeyUsername = "username"
)

const (
	CookieKeyToken = "token"
)
