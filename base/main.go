package base

import (
	"net/http"

	"louapi/base/controller"
	"louapi/base/repository"
	"louapi/base/service"
	"louapi/config"
	"louapi/middlewares"
	"louapi/model"
	"louapi/utils"
)

func BuildRoutes[T utils.Namable](handler *config.JWTHandler, col string) *http.ServeMux {
	mux := http.NewServeMux()
	authMux := middlewares.New(mux, handler)

	repo := repository.New[T](config.DB.Collection(col))
	svc := service.New[T](repo)
	ctrl := controller.New[T](svc, col, handler)

	mux.HandleFunc("GET /", ctrl.List)
	mux.HandleFunc("GET /{id}", ctrl.Get)

	authMux.HandleFunc("POST /", ctrl.Create)
	authMux.HandleFunc("PUT /{id}", ctrl.Update)
	authMux.HandleFunc("DELETE /{id}", ctrl.Delete)

	return mux
}

// Generic routes
func EducationRoutes(handler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Education](handler, "educations")
}

func ExperienceRoutes(handler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Experience](handler, "experiences")
}

func ProjectRoutes(handler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Project](handler, "projects")
}

func PublicationsRoutes(handler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Publications](handler, "publications")
}

func SkillRoutes(handler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Skill](handler, "skills")
}

func SocialRoutes(handler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Social](handler, "socials")
}

// Non-generic routes
func UserRoutes(handler *config.JWTHandler) *http.ServeMux {
	mux := http.NewServeMux()
	authMux := middlewares.New(mux, handler)

	repo := repository.NewUserRepository(config.DB.Collection("users"))
	svc := service.NewUserService(repo)
	controller := controller.NewUserController(svc, "user", handler)

	mux.HandleFunc("GET /", controller.List)
	mux.HandleFunc("GET /{id}", controller.Get)
	mux.HandleFunc("POST /register", controller.Register)
	mux.HandleFunc("POST /login", controller.Login)

	authMux.HandleFunc("PUT /{id}", controller.Update)
	authMux.HandleFunc("DELETE /{id}", controller.Delete)
	authMux.HandleFunc("GET /self", controller.Self)

	return mux
}
