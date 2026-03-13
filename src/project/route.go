package project

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/middlewares"
)

func Routes(jwtHandler *config.JWTHandler) *http.ServeMux {
	mux := http.NewServeMux()
	autMux := middlewares.New(mux, jwtHandler)
	controller := newController()

	mux.HandleFunc("GET /", controller.list)
	mux.HandleFunc("GET /{id}", controller.get)

	autMux.Mux.HandleFunc("POST /", controller.create)
	autMux.Mux.HandleFunc("PUT /{id}", controller.update)
	autMux.Mux.HandleFunc("DELETE /{id}", controller.delete)

	return mux
}
