package service

import (
	"louapi/base/repository"
	"louapi/model"
)

type EducationService struct {
	*Service[model.Education]
}

func NewEducationService(repo *repository.EducationRepository) *EducationService {
	return &EducationService{Service: New[model.Education](repo.Repository)}
}
