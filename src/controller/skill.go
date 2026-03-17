package controller

import (
	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/service"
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
