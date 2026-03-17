package controller

import (
	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/service"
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
