package service

import (
	"louapi/base/repository"
	"louapi/model"
)

type PublicationsService struct {
	*Service[model.Publications]
}

func NewPublicationsService(repo *repository.PublicationsRepository) *PublicationsService {
	return &PublicationsService{Service: New[model.Publications](repo.Repository)}
}
