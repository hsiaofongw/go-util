package auth

import (
	"net/http"

	"example.com/goecho/pkg/signhelper"
	"example.com/goecho/pkg/util"
)

type AccountsManager struct {
	accounts []Account
}

func NewAccountsManager(accounts []Account) *AccountsManager {
	return &AccountsManager{accounts: accounts}
}

func (m *AccountsManager) GetAccount(username string, password string) *Account {
	for _, account := range m.accounts {
		if account.Username == username {
			if account.Password == password {
				return &account
			}
		}
	}
	return nil
}

type BasicAuthHandler struct {
	accountsManager *AccountsManager
	signer          *signhelper.Signer
	cookieKey       string

	redirectUrl         *string
	getValidRedirectURL func(r *http.Request) *string
}

type Account struct {
	Username string
	Password string
}

type BasicAuthGuardConfiguration struct {
	AccountsManager *AccountsManager
	Signer          *signhelper.Signer
	CookieKey       string
	RedirectUrl     *string
}

func NewBasicAuthHandler(config BasicAuthGuardConfiguration) *BasicAuthHandler {
	return &BasicAuthHandler{accountsManager: config.AccountsManager, signer: config.Signer, cookieKey: config.CookieKey, redirectUrl: config.RedirectUrl}
}

const ClaimKeyUsername = "username"

func (h *BasicAuthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, ok := r.BasicAuth()
	if !ok {
		util.RespondWithBasicAuth(w, "Restricted")
		return
	}

	account := h.accountsManager.GetAccount(username, password)
	if account == nil {
		util.RespondWithBasicAuth(w, "Restricted")
		return
	}

	claims := map[string]string{
		ClaimKeyUsername: account.Username,
	}

	token, err := h.signer.SignWithClaims(claims)
	if err != nil {
		util.RespondWithBasicAuth(w, "Restricted")
		return
	}

	cookie := &http.Cookie{
		Name:  h.cookieKey,
		Value: token,
		Path:  "/",
	}

	http.SetCookie(w, cookie)

	redirectUrl := ""
	if h.redirectUrl != nil {
		redirectUrl = *h.redirectUrl
	}

	if redirectUrl == "" {
		util.RespondSuccess(w, claims)
		return
	}

	http.Redirect(w, r, redirectUrl, http.StatusTemporaryRedirect)
}
