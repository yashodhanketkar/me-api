package config

import (
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/yashodhanketkar/meapi/src/utils"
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

func (j *JWTHandler) Generate(payload *utils.JWTPayload) string {
	claims := jwt.MapClaims{
		"sub": payload,
		"exp": jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
		"iat": jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.secret))
	if err != nil {
		log.Fatalf("Error generating JWT token: %v", err)
	}

	return tokenString
}

func (j *JWTHandler) Validate(tokenString string) (*utils.JWTPayload, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrInvalidKeyType
		}
		return []byte(j.secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		sub, ok := claims["sub"].(map[string]interface{})
		if !ok {
			return nil, jwt.ErrTokenInvalidClaims
		}

		id, ok := sub["ID"].(string)
		if !ok {
			return nil, jwt.ErrTokenInvalidClaims
		}

		return &utils.JWTPayload{ID: id}, nil
	}

	return nil, jwt.ErrTokenInvalidClaims
}
