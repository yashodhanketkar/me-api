package controller

import (
	"louapi/base/service"
	"louapi/config"
	"louapi/model"
)

type PublicationsController struct {
	*Controller[model.Publications]
}

func NewPublicationsController(
	svc *service.PublicationsService,
	name string,
	jwt *config.JWTHandler,
) *PublicationsController {
	return &PublicationsController{
		Controller: New[model.Publications](svc.Service, name, jwt),
	}
}
