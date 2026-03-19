package service

import (
	"louapi/base/repository"
	"louapi/model"
)

type UserService struct {
	*Service[model.User]
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{Service: New[model.User](repo.Repository)}
}
