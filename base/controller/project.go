package controller

import (
	"louapi/base/service"
	"louapi/config"
	"louapi/model"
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
