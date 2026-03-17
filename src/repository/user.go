package repository

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UserRepository struct {
	*Repository[model.User]
}

func NewUserRepository(col *mongo.Collection) *UserRepository {
	return &UserRepository{
		Repository: New[model.User](col),
	}
}
