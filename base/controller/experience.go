package controller

import (
	"louapi/base/service"
	"louapi/config"
	"louapi/model"
)

type ExperienceController struct {
	*Controller[model.Experience]
}

func NewExperienceController(
	svc *service.ExperienceService,
	name string,
	jwt *config.JWTHandler,
) *ExperienceController {
	return &ExperienceController{
		Controller: New[model.Experience](svc.Service, name, jwt),
	}
}
