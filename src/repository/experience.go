package repository

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ExperienceRepository struct {
	*Repository[model.Experience]
}

func NewExperienceRepository(col *mongo.Collection) *ExperienceRepository {
	return &ExperienceRepository{
		Repository: New[model.Experience](col),
	}
}
