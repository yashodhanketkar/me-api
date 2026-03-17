package route

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/controller"
	"github.com/yashodhanketkar/meapi/src/middlewares"
	"github.com/yashodhanketkar/meapi/src/repository"
	"github.com/yashodhanketkar/meapi/src/service"
)

func SkillRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	mux := http.NewServeMux()
	authMux := middlewares.New(mux, jwtHandler)

	repo := repository.NewSkillRepository(config.DB.Collection("skills"))
	svc := service.NewSkillService(repo)
	controller := controller.NewSkillController(svc, "skill", jwtHandler)

	mux.HandleFunc("GET /", controller.List)
	mux.HandleFunc("GET /{id}", controller.Get)

	authMux.HandleFunc("POST /", controller.Create)
	authMux.HandleFunc("PUT /{id}", controller.Update)
	authMux.HandleFunc("DELETE /{id}", controller.Delete)

	return mux
}
