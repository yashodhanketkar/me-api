package server

import (
	"net/http"

	"louapi/config"
)

type Endpoint struct {
	Prefix  string
	Handler func(jh *config.JWTHandler) *http.ServeMux
}
