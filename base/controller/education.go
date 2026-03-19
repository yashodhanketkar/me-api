package controller

import (
	"louapi/base/service"
	"louapi/config"
	"louapi/model"
)

type EducationController struct {
	*Controller[model.Education]
}

func NewEducationController(
	svc *service.EducationService,
	name string,
	jwt *config.JWTHandler,
) *EducationController {
	return &EducationController{
		Controller: New[model.Education](svc.Service, name, jwt),
	}
}
