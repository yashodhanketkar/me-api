package service

import (
	"louapi/base/repository"
	"louapi/model"
)

type SocialService struct {
	*Service[model.Social]
}

func NewSocialService(repo *repository.SocialRepository) *SocialService {
	return &SocialService{Service: New[model.Social](repo.Repository)}
}
