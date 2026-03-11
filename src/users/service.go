package users

import (
	"context"
	"time"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type service struct {
	col *mongo.Collection
}

func newService() *service {
	collection := config.DB.Collection("users")

	return &service{col: collection}
}

func (s *service) create(user CreateUser) error {
	return nil
}

func (s *service) list() ([]models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := s.col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	var users []models.User

	if err := cur.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

func (s *service) get(id string) (models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return models.User{}, err
	}

	res := s.col.FindOne(ctx, bson.M{"_id": objId})

	var user models.User
	if err := res.Decode(&user); err != nil {
		return user, err
	}

	return user, nil
}
