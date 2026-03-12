package server

import (
	"net/http"
)

func RouteStaging(mainMux *http.ServeMux, endpoints []Endpoint) {
	for i := range endpoints {
		registerRoutes(mainMux, endpoints[i])
	}
}

func registerRoutes(p *http.ServeMux, e Endpoint) {
	pattern := e.Prefix

	if pattern[len(pattern)-1] != '/' {
		pattern += "/"
	}

	p.Handle(e.Prefix+"/", http.StripPrefix(e.Prefix, e.Handler()))
}
