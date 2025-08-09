package redirect

import (
	"net/http"

	"example.com/go-auth/pkg/util"
)

type RedirectHandler struct {
	next                http.Handler
	redirectUrl         *string
	getValidRedirectURL func(r *http.Request) *string
}

type RedirectHandlerConfiguration struct {
	RedirectUrl         *string
	GetValidRedirectURL func(r *http.Request) *string
}

func NewRedirectHandler(next http.Handler, config RedirectHandlerConfiguration) *RedirectHandler {
	return &RedirectHandler{next: next, redirectUrl: config.RedirectUrl, getValidRedirectURL: config.GetValidRedirectURL}
}

func (h *RedirectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	redirectUrl := ""
	if h.redirectUrl != nil {
		redirectUrl = *h.redirectUrl
	} else if h.getValidRedirectURL != nil {
		redirUrlMaybe := h.getValidRedirectURL(r)
		if redirUrlMaybe == nil {
			util.RespondError(w, "Invalid redirect URL", http.StatusBadRequest)
			return
		}
		redirectUrl = *redirUrlMaybe
	}

	if redirectUrl == "" {
		h.next.ServeHTTP(w, r)
		return
	}

	http.Redirect(w, r, redirectUrl, http.StatusTemporaryRedirect)
}
