package service

import (
	"louapi/base/repository"
	"louapi/model"
)

type ProjectService struct {
	*Service[model.Project]
}

func NewProjectService(repo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{Service: New[model.Project](repo.Repository)}
}
