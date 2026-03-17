package controller

import (
	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/service"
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
