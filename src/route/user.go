package route

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/controller"
	"github.com/yashodhanketkar/meapi/src/middlewares"
	"github.com/yashodhanketkar/meapi/src/repository"
	"github.com/yashodhanketkar/meapi/src/service"
)

func UserRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	mux := http.NewServeMux()
	authMux := middlewares.New(mux, jwtHandler)

	repo := repository.NewUserRepository(config.DB.Collection("users"))
	svc := service.NewUserService(repo)
	controller := controller.NewUserController(svc, "user", jwtHandler)

	mux.HandleFunc("GET /", controller.List)
	mux.HandleFunc("GET /{id}", controller.Get)
	mux.HandleFunc("POST /register", controller.Register)
	mux.HandleFunc("POST /login", controller.Login)

	authMux.HandleFunc("PUT /{id}", controller.Update)
	authMux.HandleFunc("DELETE /{id}", controller.Delete)
	authMux.HandleFunc("GET /self", controller.Self)

	return mux
}
