package service

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/repository"
)

type PublicationsService struct {
	*Service[model.Publications]
}

func NewPublicationsService(repo *repository.PublicationsRepository) *PublicationsService {
	return &PublicationsService{Service: New[model.Publications](repo.Repository)}
}
