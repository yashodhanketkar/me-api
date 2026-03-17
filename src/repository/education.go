package repository

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type EducationRepository struct {
	*Repository[model.Education]
}

func NewEducationRepository(col *mongo.Collection) *EducationRepository {
	return &EducationRepository{
		Repository: New[model.Education](col),
	}
}
