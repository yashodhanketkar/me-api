package repository

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type PublicationsRepository struct {
	*Repository[model.Publications]
}

func NewPublicationsRepository(col *mongo.Collection) *PublicationsRepository {
	return &PublicationsRepository{
		Repository: New[model.Publications](col),
	}
}
