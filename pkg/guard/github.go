package guard

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/go-util/pkg/consts"
	"example.com/go-util/pkg/signhelper"
	"example.com/go-util/pkg/util"
	"github.com/golang-jwt/jwt/v5"
)

type GithubOAuthGuardConfiguration struct {
	ClientID        string
	ClientSecret    string
	RedirectBase    string
	RedirectPath    string
	Scopes          []string
	LoginPathSuffix string
	SetCookie       func(w http.ResponseWriter, r *http.Request, claims jwt.MapClaims) error
	Signer          signhelper.ISigner
}

type GithubOAuthGuard struct {
	clientID        string
	clientSecret    string
	redirectBase    string
	redirectPath    string
	scopes          []string
	loginPathSuffix string
	next            http.Handler
	signer          signhelper.ISigner
	setCookie       func(w http.ResponseWriter, r *http.Request, claims jwt.MapClaims) error
}

type GithubAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

type GithubProfileAPIResponse struct {
	Login     string  `json:"login"`
	ID        int     `json:"id"`
	AvatarURL string  `json:"avatar_url"`
	Name      string  `json:"name"`
	Email     *string `json:"email,omitempty"`
	Bio       *string `json:"bio,omitempty"`
}

func NewGithubOAuthGuard(next http.Handler, config GithubOAuthGuardConfiguration) *GithubOAuthGuard {
	return &GithubOAuthGuard{
		clientID:        config.ClientID,
		clientSecret:    config.ClientSecret,
		redirectBase:    config.RedirectBase,
		redirectPath:    config.RedirectPath,
		scopes:          config.Scopes,
		loginPathSuffix: config.LoginPathSuffix,
		next:            next,
		setCookie:       config.SetCookie,
		signer:          config.Signer,
	}
}

func (h *GithubOAuthGuard) getOnetimeNonce() string {
	now := time.Now().Unix()
	claims := jwt.MapClaims{
		"timestamp": strconv.FormatInt(now, 10),
	}
	token, err := h.signer.SignWithClaims(claims)
	if err != nil {
		panic(err)
	}
	return token
}

func (h *GithubOAuthGuard) verifyOnetimeNonce(token string) (bool, error) {
	claims, err := h.signer.VerifyForClaims(token)
	if err != nil {
		return false, err
	}
	if timestampstr, ok := claims["timestamp"].(string); ok {
		timestamp, err := strconv.ParseInt(timestampstr, 10, 64)
		if err != nil {
			return false, err
		}
		now := time.Now().Unix()
		if now-timestamp > 60*60*24 {
			return false, errors.New("nonce expired")
		}
		return true, nil
	} else {
		return false, errors.New("nonce not found")
	}
}

func (h *GithubOAuthGuard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Println(r.URL.Path)
	if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, h.loginPathSuffix) {
		searchParams := url.Values{}
		searchParams.Set("client_id", h.clientID)
		searchParams.Set("redirect_uri", h.redirectBase+h.redirectPath)
		searchParams.Set("scope", strings.Join(h.scopes, ", "))
		searchParams.Set("state", h.getOnetimeNonce())
		searchParams.Set("allow_signup", "true")

		fullRedirUrl := "https://github.com/login/oauth/authorize?" + searchParams.Encode()
		http.Redirect(w, r, fullRedirUrl, http.StatusTemporaryRedirect)
	} else if r.Method == http.MethodGet && r.URL.Path == h.redirectPath {
		code := r.URL.Query().Get("code")
		if code == "" {
			util.RespondError(w, "Code is required", http.StatusBadRequest)
			return
		}
		state := r.URL.Query().Get("state")
		ok, err := h.verifyOnetimeNonce(state)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !ok {
			util.RespondError(w, "Invalid state", http.StatusBadRequest)
			return
		}

		req, err := http.NewRequest(http.MethodPost, "https://github.com/login/oauth/access_token?"+url.Values{
			"client_id":     {h.clientID},
			"client_secret": {h.clientSecret},
			"code":          {code},
			"redirect_uri":  {h.redirectBase + h.redirectPath},
		}.Encode(), nil)
		if err != nil {
			panic(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respObj := new(GithubAccessTokenResponse)
		err = json.NewDecoder(resp.Body).Decode(respObj)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		req, err = http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
		if err != nil {
			panic(err)
		}
		req.Header.Set("Authorization", "Bearer "+respObj.AccessToken)
		resp, err = http.DefaultClient.Do(req)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		profileRespObj := new(GithubProfileAPIResponse)
		err = json.NewDecoder(resp.Body).Decode(profileRespObj)
		if err != nil {
			util.RespondError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), consts.ContextKeyGithubID, profileRespObj.ID)
		ctx = context.WithValue(ctx, consts.ContextKeyUsername, profileRespObj.Login)
		ctx = context.WithValue(ctx, consts.ContextKeyGithubName, profileRespObj.Login)
		ctx = context.WithValue(ctx, consts.ContextKeyGithubEmail, profileRespObj.Email)

		if h.setCookie != nil {
			claims := jwt.MapClaims{
				"username": profileRespObj.Login,
				"gh_uname": profileRespObj.Login,
				"gh_id":    profileRespObj.ID,
			}
			if err := h.setCookie(w, r, claims); err != nil {
				util.RespondError(w, "Failed to set cookie", http.StatusInternalServerError)
				return
			}
		}

		h.next.ServeHTTP(w, r.WithContext(ctx))
	} else {
		util.RespondError(w, "Invalid request", http.StatusBadRequest)
	}

}
