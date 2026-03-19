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

func BuildRoutes[T utils.Namable](
	jwtHandler *config.JWTHandler,
	collection string,
) *http.ServeMux {
	mux := http.NewServeMux()
	authMux := middlewares.New(mux, jwtHandler)

	repo := repository.New[T](config.DB.Collection(collection))
	svc := service.New[T](repo)
	ctrl := controller.New[T](svc, collection, jwtHandler)

	mux.HandleFunc("GET /", ctrl.List)
	mux.HandleFunc("GET /{id}", ctrl.Get)

	authMux.HandleFunc("POST /", ctrl.Create)
	authMux.HandleFunc("PUT /{id}", ctrl.Update)
	authMux.HandleFunc("DELETE /{id}", ctrl.Delete)

	return mux
}

// Eneric routes
func EducationRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Education](jwtHandler, "educations")
}

func ExperienceRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Experience](jwtHandler, "experiences")
}

func ProjectRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Project](jwtHandler, "projects")
}

func PublicationsRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Publications](jwtHandler, "publications")
}

func SkillRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Skill](jwtHandler, "skills")
}

func SocialRoutes(jwtHandler *config.JWTHandler) *http.ServeMux {
	return BuildRoutes[model.Social](jwtHandler, "socials")
}

// Non-generic routes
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
