package users

import (
	"context"
	"time"

	"github.com/yashodhanketkar/meapi/src/config"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type repository struct {
	col *mongo.Collection
}

func newRespository() *repository {
	collection := config.DB.Collection("users")
	return &repository{col: collection}
}

func (r *repository) create(user User) (*bson.ObjectID, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := r.col.InsertOne(ctx, user)
	if err != nil {
		return nil, err
	}

	id := cur.InsertedID.(bson.ObjectID)

	return &id, nil
}

func (r *repository) findById(id bson.ObjectID) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res := r.col.FindOne(ctx, bson.M{"_id": id})
	var user User
	if err := res.Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) findByEmail(email string) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res := r.col.FindOne(ctx, bson.M{"email": email})
	var user User
	if err := res.Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) findAll() ([]User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := r.col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	var users []User
	if err := cur.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *repository) updateById(id bson.ObjectID, user bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": user}); err != nil {
		return err
	}

	return nil
}

func (r *repository) deleteById(id bson.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := r.col.DeleteOne(ctx, bson.M{"_id": id}); err != nil {
		return err
	}

	return nil
}
