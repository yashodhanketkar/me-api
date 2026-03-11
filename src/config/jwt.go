package config

import (
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTHandler struct {
	secret string
}

func NewJWTHandler() *JWTHandler {
	jwt := os.Getenv("ME_JWT_SECRET")
	if jwt == "" {
		log.Fatal("JWT is not set")
	}

	return &JWTHandler{
		secret: jwt,
	}
}

func (j *JWTHandler) Generate(payload string) string {
	claims := jwt.MapClaims{
		"sub": payload,
		"exp": jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
		"iat": jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.secret))
	if err != nil {
		log.Fatal(err)
	}

	return tokenString
}

func (j *JWTHandler) Validate(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrInvalidKeyType
		}
		return []byte(j.secret), nil
	})

	if err != nil {
		return "", err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		payload, ok := claims["sub"].(string)
		if !ok {
			return "", jwt.ErrTokenInvalidClaims
		}
		return payload, nil
	}

	return "", jwt.ErrTokenInvalidClaims
}
