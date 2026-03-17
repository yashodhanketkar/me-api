package service

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/repository"
)

type SocialService struct {
	*Service[model.Social]
}

func NewSocialService(repo *repository.SocialRepository) *SocialService {
	return &SocialService{Service: New[model.Social](repo.Repository)}
}
