package controller

import (
	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/service"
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
