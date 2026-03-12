package server

import "net/http"

type Endpoint struct {
	Prefix  string
	Handler func() *http.ServeMux
}

type Middleware func(http.Handler) http.Handler
