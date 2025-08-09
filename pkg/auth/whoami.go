package auth

import (
	"net/http"

	"example.com/go-auth/pkg/consts"
	"example.com/go-auth/pkg/util"
)

func NewWhoamiHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if uname, ok := r.Context().Value(consts.ContextKeyUsername).(string); ok && uname != "" {
			util.RespondSuccess(w, map[string]string{
				"username": uname,
			})
			return
		}
		util.RespondError(w, "Unauthorized", http.StatusUnauthorized)
	})
}
