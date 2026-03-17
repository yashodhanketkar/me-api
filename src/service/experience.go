package service

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/repository"
)

type ExperienceService struct {
	*Service[model.Experience]
}

func NewExperienceService(repo *repository.ExperienceRepository) *ExperienceService {
	return &ExperienceService{Service: New[model.Experience](repo.Repository)}
}
