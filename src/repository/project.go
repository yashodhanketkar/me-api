package repository

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ProjectRepository struct {
	*Repository[model.Project]
}

func NewProjectRepository(col *mongo.Collection) *ProjectRepository {
	return &ProjectRepository{
		Repository: New[model.Project](col),
	}
}
