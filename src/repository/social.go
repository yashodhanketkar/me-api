package repository

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type SocialRepository struct {
	*Repository[model.Social]
}

func NewSocialRepository(col *mongo.Collection) *SocialRepository {
	return &SocialRepository{
		Repository: New[model.Social](col),
	}
}
