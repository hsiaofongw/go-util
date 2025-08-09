package signhelper

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type ISigner interface {
	SignWithClaims(claims jwt.MapClaims) (string, error)
	VerifyForClaims(tokenString string) (jwt.MapClaims, error)
}

type Signer struct {
	secret []byte
}

func NewSigner(secret []byte) *Signer {
	return &Signer{secret: secret}
}

func (s *Signer) SignWithClaims(claims jwt.MapClaims) (string, error) {
	now := time.Now().Unix()
	notAfter := now + 7*24*60*60
	claimsObject := jwt.MapClaims{
		"iat": now,
		"exp": notAfter,
	}
	for key, value := range claims {
		if key == "iat" || key == "exp" {
			continue
		}
		claimsObject[key] = value
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claimsObject)
	return token.SignedString(s.secret)
}

func (s *Signer) VerifyForClaims(tokenString string) (jwt.MapClaims, error) {

	hmacSampleSecret := s.secret

	tokenObject, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return hmacSampleSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}

	if claims, ok := tokenObject.Claims.(jwt.MapClaims); ok {
		return claims, nil
	} else {
		return nil, errors.New("invalid token")
	}
}
