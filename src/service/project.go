package service

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/repository"
)

type ProjectService struct {
	*Service[model.Project]
}

func NewProjectService(repo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{Service: New[model.Project](repo.Repository)}
}
