package controller

import (
	"louapi/base/service"
	"louapi/config"
	"louapi/model"
)

type SkillController struct {
	*Controller[model.Skill]
}

func NewSkillController(
	svc *service.SkillService,
	name string,
	jwt *config.JWTHandler,
) *SkillController {
	return &SkillController{
		Controller: New[model.Skill](svc.Service, name, jwt),
	}
}
