package users

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/middlewares"
)

func Routes(jwtHandler *config.JWTHandler) *http.ServeMux {
	mux := http.NewServeMux()
	autMux := middlewares.New(mux, jwtHandler)
	controller := newController()

	mux.HandleFunc("POST /", controller.create)
	mux.HandleFunc("GET /", controller.list)
	mux.HandleFunc("GET /{id}", controller.get)

	autMux.HandlerFunc("PUT /{id}", controller.update)
	autMux.HandlerFunc("DELETE /{id}", controller.delete)

	return mux
}
