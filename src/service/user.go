package service

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/repository"
)

type UserService struct {
	*Service[model.User]
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{Service: New[model.User](repo.Repository)}
}
