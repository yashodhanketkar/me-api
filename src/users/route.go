package users

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/middlewares"
)

func Routes(jwtHandler *config.JWTHandler) *http.ServeMux {
	mux := http.NewServeMux()
	autMux := middlewares.New(mux, jwtHandler)
	controller := newController(jwtHandler)

	mux.HandleFunc("POST /register/", controller.create)
	mux.HandleFunc("POST /login/", controller.login)

	mux.HandleFunc("GET /", controller.list)
	mux.HandleFunc("GET /{id}", controller.get)

	autMux.HandleFunc("GET /me/", controller.getSelf)
	autMux.HandleFunc("PUT /{id}", controller.update)
	autMux.HandleFunc("DELETE /{id}", controller.delete)

	return mux
}
