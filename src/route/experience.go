package route

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/controller"
	"github.com/yashodhanketkar/meapi/src/middlewares"
	"github.com/yashodhanketkar/meapi/src/repository"
	"github.com/yashodhanketkar/meapi/src/service"
)

func ExperienceRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	mux := http.NewServeMux()
	authMux := middlewares.New(mux, jwtHandler)

	repo := repository.NewExperienceRepository(config.DB.Collection("experience"))
	svc := service.NewExperienceService(repo)
	controller := controller.NewExperienceController(svc, "experience", jwtHandler)

	mux.HandleFunc("GET /", controller.List)
	mux.HandleFunc("GET /{id}", controller.Get)

	authMux.HandleFunc("POST /", controller.Create)
	authMux.HandleFunc("PUT /{id}", controller.Update)
	authMux.HandleFunc("DELETE /{id}", controller.Delete)

	return mux
}
