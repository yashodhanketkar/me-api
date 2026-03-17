package controller

import (
	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/service"
)

type SocialController struct {
	*Controller[model.Social]
}

func NewSocialController(
	svc *service.SocialService,
	name string,
	jwt *config.JWTHandler,
) *SocialController {
	return &SocialController{
		Controller: New[model.Social](svc.Service, name, jwt),
	}
}
