package auth

import (
	"context"
	"net/http"

	"example.com/go-util/pkg/consts"
	"example.com/go-util/pkg/util"
	"github.com/golang-jwt/jwt/v5"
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

type BasicAuthGuard struct {
	accountsManager *AccountsManager
	next            http.Handler
	setCookie       func(w http.ResponseWriter, r *http.Request, claims jwt.MapClaims) error
}

type Account struct {
	Username string
	Password string
}

type BasicAuthGuardConfiguration struct {
	AccountsManager *AccountsManager
	SetCookie       func(w http.ResponseWriter, r *http.Request, claims jwt.MapClaims) error
}

func NewBasicAuthGuard(next http.Handler, config BasicAuthGuardConfiguration) *BasicAuthGuard {
	return &BasicAuthGuard{accountsManager: config.AccountsManager, setCookie: config.SetCookie, next: next}
}

const ClaimKeyUsername = "username"

func (h *BasicAuthGuard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

	ctx := context.WithValue(r.Context(), consts.ContextKeyUsername, account.Username)

	claims := jwt.MapClaims{
		ClaimKeyUsername: account.Username,
	}

	if h.setCookie != nil {
		if err := h.setCookie(w, r, claims); err != nil {
			util.RespondError(w, "Failed to set cookie", http.StatusInternalServerError)
			return
		}
	}

	h.next.ServeHTTP(w, r.WithContext(ctx))
}
