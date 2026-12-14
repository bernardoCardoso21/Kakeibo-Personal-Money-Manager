package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func SignTestToken(secret []byte, sub string, exp time.Time) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   sub,
		ExpiresAt: jwt.NewNumericDate(exp),
	}).SignedString(secret)
}
