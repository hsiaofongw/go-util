package auth

import (
	"net/http"

	"example.com/goecho/pkg/consts"
	"example.com/goecho/pkg/util"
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
