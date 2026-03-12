package server

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
)

func RouteStaging(mainMux *http.ServeMux, jwtHandler *config.JWTHandler, endpoints []Endpoint) {
	for i := range endpoints {
		registerRoutes(mainMux, jwtHandler, endpoints[i])
	}
}

func registerRoutes(p *http.ServeMux, jh *config.JWTHandler, e Endpoint) {
	pattern := e.Prefix

	if pattern[len(pattern)-1] != '/' {
		pattern += "/"
	}

	p.Handle(pattern, http.StripPrefix(e.Prefix, e.Handler(jh)))
}
