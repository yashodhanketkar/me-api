package service

import (
	"louapi/base/repository"
	"louapi/model"
)

type ExperienceService struct {
	*Service[model.Experience]
}

func NewExperienceService(repo *repository.ExperienceRepository) *ExperienceService {
	return &ExperienceService{Service: New[model.Experience](repo.Repository)}
}
