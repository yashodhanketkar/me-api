package service

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/repository"
)

type EducationService struct {
	*Service[model.Education]
}

func NewEducationService(repo *repository.EducationRepository) *EducationService {
	return &EducationService{Service: New[model.Education](repo.Repository)}
}
