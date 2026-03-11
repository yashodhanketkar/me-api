package main

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/users"
)

type Endpoint struct {
	prefix  string
	handler func() *http.ServeMux
}

func main() {
	config.ConnectMongo()
	mainMux := http.NewServeMux()
	routeStaging(mainMux)
	http.ListenAndServe(":5000", mainMux)
}

func routeStaging(mainMux *http.ServeMux) {
	var endpoints = []Endpoint{
		{"/users", users.Routes},
	}

	for i := range endpoints {
		RegisterRoutes(mainMux, endpoints[i])
	}
}

func RegisterRoutes(p *http.ServeMux, e Endpoint) {
	pattern := e.prefix

	if pattern[len(pattern)-1] != '/' {
		pattern += "/"
	}

	p.Handle(e.prefix+"/", http.StripPrefix(e.prefix, e.handler()))
}
