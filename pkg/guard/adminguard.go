package guard

import (
	"net/http"
	"strings"

	"example.com/goecho/pkg/util"
)

type AdminGuard struct {
	next http.Handler
}

func NewAdminGuard(next http.Handler) *AdminGuard {
	return &AdminGuard{next: next}
}

const roleField = "X-RBAC-Role"

func (g *AdminGuard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		g.next.ServeHTTP(w, r)
		return
	}

	role := r.Header.Get(roleField)
	if role == "" {
		role = r.Header.Get(strings.ToLower(roleField))
	}

	if role == "" {
		util.RespondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if role != "admin" {
		util.RespondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	g.next.ServeHTTP(w, r)
}
