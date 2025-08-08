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
}

type Account struct {
	Username string
	Password string
}

func NewBasicAuthHandler(accountsManager *AccountsManager, signer *signhelper.Signer, cookieKey string) *BasicAuthHandler {
	return &BasicAuthHandler{accountsManager: accountsManager, signer: signer, cookieKey: cookieKey}
}

const ClaimKeyUsername = "username"

func (h *BasicAuthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, ok := r.BasicAuth()
	if !ok {
		util.RespondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	account := h.accountsManager.GetAccount(username, password)
	if account == nil {
		util.RespondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	claims := map[string]string{
		ClaimKeyUsername: account.Username,
	}

	token, err := h.signer.SignWithClaims(claims)
	if err != nil {
		util.RespondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	cookie := &http.Cookie{
		Name:  h.cookieKey,
		Value: token,
		Path:  "/",
	}

	util.RespondWithSetCookie(w, cookie, http.StatusOK, claims)
}
