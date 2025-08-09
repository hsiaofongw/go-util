package guard

import (
	"log"
	"net/http"
)

type WithLog struct {
	next http.Handler
}

func NewWithLog(next http.Handler) *WithLog {
	return &WithLog{next: next}
}

func (wl *WithLog) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
	wl.next.ServeHTTP(w, r)
}
