package guard

import (
	"context"
	"net/http"

	"example.com/goecho/pkg/auth"
	"example.com/goecho/pkg/signhelper"
)

type SessionExtractHandler struct {
	next   http.Handler
	signer *signhelper.Signer
}

func NewSessionExtractHandler(next http.Handler, signer *signhelper.Signer) *SessionExtractHandler {
	return &SessionExtractHandler{next: next, signer: signer}
}

type ContextKey string

func (h *SessionExtractHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("token")
	if err == nil {
		claims, err := h.signer.VerifyWithUsername(cookie.Value)
		if err == nil {
			ctx := context.WithValue(r.Context(), ContextKey(auth.ClaimKeyUsername), claims[auth.ClaimKeyUsername])
			h.next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
	}

	h.next.ServeHTTP(w, r)
}
