package guard

import (
	"net/http"

	"example.com/go-util/pkg/consts"
	"example.com/go-util/pkg/util"
)

type AdminGuard struct {
	next          http.Handler
	adminUsername string
}

func NewAdminGuard(next http.Handler, adminUsername string) *AdminGuard {
	return &AdminGuard{next: next, adminUsername: adminUsername}
}

func (g *AdminGuard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		g.next.ServeHTTP(w, r)
		return
	}

	username := r.Context().Value(consts.ContextKeyUsername)
	if username == nil {
		util.RespondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if username != g.adminUsername {
		util.RespondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	g.next.ServeHTTP(w, r)
}
