package server

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
)

type Endpoint struct {
	Prefix  string
	Handler func(jh *config.JWTHandler) *http.ServeMux
}
