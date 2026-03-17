package service

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/repository"
)

type SkillService struct {
	*Service[model.Skill]
}

func NewSkillService(repo *repository.SkillRepository) *SkillService {
	return &SkillService{Service: New[model.Skill](repo.Repository)}
}
