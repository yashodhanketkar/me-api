package controller

import (
	"louapi/base/service"
	"louapi/config"
	"louapi/model"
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
