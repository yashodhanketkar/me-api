package service

import (
	"louapi/base/repository"
	"louapi/model"
)

type SkillService struct {
	*Service[model.Skill]
}

func NewSkillService(repo *repository.SkillRepository) *SkillService {
	return &SkillService{Service: New[model.Skill](repo.Repository)}
}
