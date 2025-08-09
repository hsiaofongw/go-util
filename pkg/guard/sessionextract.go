package guard

import (
	"context"
	"net/http"

	"example.com/go-util/pkg/consts"
	"example.com/go-util/pkg/signhelper"
)

type SessionExtractHandler struct {
	next      http.Handler
	signer    *signhelper.Signer
	cookieKey string
}

func NewSessionExtractHandler(next http.Handler, signer *signhelper.Signer, cookieKey string) *SessionExtractHandler {
	return &SessionExtractHandler{next: next, signer: signer, cookieKey: cookieKey}
}

func (h *SessionExtractHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(h.cookieKey)
	if err == nil {
		claims, err := h.signer.VerifyForClaims(cookie.Value)
		if err == nil {
			ctx := context.WithValue(r.Context(), consts.ContextKeyUsername, claims[consts.ClaimKeyUsername])
			h.next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
	}

	h.next.ServeHTTP(w, r)
}
