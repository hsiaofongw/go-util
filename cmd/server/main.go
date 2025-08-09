package main

import (
	"log"
	"net/http"
	"os"

	"example.com/go-auth/pkg/auth"
	"example.com/go-auth/pkg/comment"
	"example.com/go-auth/pkg/consts"
	"example.com/go-auth/pkg/guard"
	"example.com/go-auth/pkg/redirect"
	"example.com/go-auth/pkg/signhelper"
	"example.com/go-auth/pkg/util"
	"github.com/alecthomas/kong"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"gopkg.in/yaml.v3"
)

type CLI struct {
	Bind   string `name:"bind" help:"Bind address, for example :8083"`
	Config string `name:"config" help:"Path to the configuration file."`
}

// use a single instance of Validate, it caches struct info
var validate *validator.Validate

type GlobalConfigAdminUser struct {
	Username string
	Password string
}

type GlobalConfigGithub struct {
	ClientID        string
	ClientSecret    string
	RedirectBase    string
	RedirectPath    string
	Scopes          []string
	LoginPathSuffix string
}
type GlobalConfiguration struct {
	ValidOrigins   []string
	ValidHostPorts []string
	AdminUser      GlobalConfigAdminUser
	AdminSecret    string
	Github         GlobalConfigGithub
	Bind           string
}

type Rawconfigtype struct {
	ValidOrigins   []string `yaml:"valid_origins,omitempty"`
	ValidHostPorts []string `yaml:"valid_host_ports,omitempty"`
	AdminUser      struct {
		Username     string `yaml:"username,omitempty"`
		Password     string `yaml:"password,omitempty"`
		PasswordFile string `yaml:"password_file,omitempty"`
	} `yaml:"admin_user,omitempty"`
	AdminSecret     string `yaml:"admin_secret,omitempty"`
	AdminSecretFile string `yaml:"admin_secret_file,omitempty"`
	Github          struct {
		ClientID         string   `yaml:"client_id,omitempty"`
		ClientSecret     string   `yaml:"client_secret,omitempty"`
		ClientSecretFile string   `yaml:"client_secret_file,omitempty"`
		RedirectBase     string   `yaml:"redirect_base,omitempty"`
		RedirectPath     string   `yaml:"redirect_path,omitempty"`
		Scopes           []string `yaml:"scopes,omitempty"`
		LoginPathSuffix  string   `yaml:"login_path_suffix,omitempty"`
	} `yaml:"github,omitempty"`
	Bind string `yaml:"bind"`
}

func loadConfig(cli CLI) (*GlobalConfiguration, error) {
	configPath := cli.Config

	configfile, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer configfile.Close()
	rawConfig := new(Rawconfigtype)
	err = yaml.NewDecoder(configfile).Decode(rawConfig)
	if err != nil {
		return nil, err
	}

	return &GlobalConfiguration{
		ValidOrigins:   rawConfig.ValidOrigins,
		ValidHostPorts: rawConfig.ValidHostPorts,
		AdminUser: GlobalConfigAdminUser{
			Username: rawConfig.AdminUser.Username,
			Password: util.ReadFromConfigOrValue(rawConfig.AdminUser.Password, rawConfig.AdminUser.PasswordFile),
		},
		AdminSecret: util.ReadFromConfigOrValue(rawConfig.AdminSecret, rawConfig.AdminSecretFile),
		Github: GlobalConfigGithub{
			ClientID:        rawConfig.Github.ClientID,
			ClientSecret:    util.ReadFromConfigOrValue(rawConfig.Github.ClientSecret, rawConfig.Github.ClientSecretFile),
			RedirectBase:    rawConfig.Github.RedirectBase,
			RedirectPath:    rawConfig.Github.RedirectPath,
			Scopes:          rawConfig.Github.Scopes,
			LoginPathSuffix: rawConfig.Github.LoginPathSuffix,
		},
		Bind: util.ReadValueOrDefault(cli.Bind, util.ReadValueOrDefault(rawConfig.Bind, ":8083")),
	}, nil
}

var globalConfig *GlobalConfiguration
var cli CLI

func main() {
	kong.Parse(&cli)

	var err error
	globalConfig, err = loadConfig(cli)
	if err != nil {
		panic(err)
	}

	githubScopes := globalConfig.Github.Scopes
	validOrigins := globalConfig.ValidOrigins
	validHostPorts := globalConfig.ValidHostPorts

	validate = validator.New(validator.WithRequiredStructEnabled())
	signer := signhelper.NewSigner([]byte(globalConfig.AdminSecret))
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
	commentHandler = guard.NewAdminGuard(commentHandler, globalConfig.AdminUser.Username)
	commentHandler = guard.NewSessionExtractHandler(commentHandler, signer, consts.CookieKeyToken)

	router := http.NewServeMux()

	router.Handle("/comment", commentHandler)
	accountsManager := auth.NewAccountsManager([]auth.Account{
		{Username: globalConfig.AdminUser.Username, Password: globalConfig.AdminUser.Password},
	})

	var whoAmIHandler http.Handler
	whoAmIHandler = guard.NewSessionExtractHandler(auth.NewWhoamiHandler(), signer, consts.CookieKeyToken)
	router.Handle("/auth/whoami", whoAmIHandler)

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
	router.Handle("/auth/basic", basicAuthHandler)

	var githubLoginHandler http.Handler
	githubLoginHandler = whoAmIHandler
	githubLoginHandler = redirect.NewRedirectHandler(githubLoginHandler, redirConf)
	githubLoginHandler = guard.NewGithubOAuthGuard(githubLoginHandler, guard.GithubOAuthGuardConfiguration{
		ClientID:        globalConfig.Github.ClientID,
		ClientSecret:    globalConfig.Github.ClientSecret,
		RedirectBase:    globalConfig.Github.RedirectBase,
		RedirectPath:    globalConfig.Github.RedirectPath,
		Scopes:          githubScopes,
		SetCookie:       doSetCookie,
		Signer:          signer,
		LoginPathSuffix: globalConfig.Github.LoginPathSuffix,
	})
	router.Handle("/auth/oauth/github/", githubLoginHandler)

	s := &http.Server{
		Addr:    globalConfig.Bind,
		Handler: guard.NewWithLog(router),
	}

	log.Printf("Starting server on %s\n", globalConfig.Bind)
	log.Fatal(s.ListenAndServe())

}
