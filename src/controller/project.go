package controller

import (
	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/service"
)

type ProjectController struct {
	*Controller[model.Project]
}

func NewProjectController(
	svc *service.ProjectService,
	name string,
	jwt *config.JWTHandler,
) *ProjectController {
	return &ProjectController{
		Controller: New[model.Project](svc.Service, name, jwt),
	}
}
