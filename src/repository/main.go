package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Repository[T any] struct {
	col *mongo.Collection
}

func New[T any](col *mongo.Collection) *Repository[T] {
	return &Repository[T]{col: col}
}

func (r *Repository[T]) Create(input T) (*bson.ObjectID, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := r.col.InsertOne(ctx, input)
	if err != nil {
		return nil, err
	}

	id := cur.InsertedID.(bson.ObjectID)
	return &id, nil
}

func (r *Repository[T]) FindOne(filter bson.M) (*T, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var result T
	err := r.col.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *Repository[T]) FindAll() ([]T, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	curr, err := r.col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	results := []T{}

	if err := curr.All(ctx, &results); err != nil {
		return results, err
	}

	return results, nil
}

func (r *Repository[T]) Update(id bson.ObjectID, update bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := r.col.UpdateByID(ctx, id, update); err != nil {
		return err
	}

	return nil
}

func (r *Repository[T]) Delete(id bson.ObjectID) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := r.col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return false, err
	}

	return res.DeletedCount > 0, nil
}
