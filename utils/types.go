package utils

import "net/http"

type Middleware func(http.Handler) http.Handler

type JWTPayload struct {
	ID string `json:"ID"`
}

type Namable interface {
	GetName() string
}

type Displayable interface {
	ToDisplay() any
}

type Validatable interface {
	IsValid() bool
}

type CtxKey string

const (
	AuthKey CtxKey = "auth"
)
