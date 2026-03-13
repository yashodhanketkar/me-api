package utils

import "net/http"

type Middleware func(http.Handler) http.Handler

type JWTPayload struct {
	ID string `json:"ID"`
}
