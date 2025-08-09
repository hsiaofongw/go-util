package util

import (
	"errors"
	"net/http"
)

func GetToken(r *http.Request, cookieKey *string, headerKey *string) func(r *http.Request) (string, error) {
	return func(r *http.Request) (string, error) {
		token := ""

		if cookieKey != nil {
			cookie, err := r.Cookie(*cookieKey)
			if err != nil {
				return "", err
			}
			if cookie == nil {
				return "", errors.New("cookie not found")
			}

			token = cookie.Value
		}

		if token == "" {
			if headerKey != nil {
				token = r.Header.Get(*headerKey)
			}
		}

		if token == "" {
			return "", errors.New("token not found")
		}

		return token, nil
	}
}
