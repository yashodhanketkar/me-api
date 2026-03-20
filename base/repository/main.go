package repository

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Repository[T any] struct {
	col *mongo.Collection
}

func New[T any](col *mongo.Collection) *Repository[T] {
	return &Repository[T]{col: col}
}

func (r *Repository[T]) Create(ctx context.Context, input T) (*bson.ObjectID, error) {
	cur, err := r.col.InsertOne(ctx, input)
	if err != nil {
		return nil, err
	}

	id, ok := cur.InsertedID.(bson.ObjectID)
	if !ok {
		return nil, fmt.Errorf("unexpected ID type %T", cur.InsertedID)
	}
	return &id, nil
}

func (r *Repository[T]) FindOne(ctx context.Context, filter bson.M) (*T, error) {
	var result T
	err := r.col.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *Repository[T]) FindAll(ctx context.Context) ([]T, error) {
	curr, err := r.col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer curr.Close(ctx)

	results := []T{}

	if err := curr.All(ctx, &results); err != nil {
		return results, err
	}

	return results, nil
}

func (r *Repository[T]) Update(ctx context.Context, id bson.ObjectID, update bson.M) (bool, error) {
	res, err := r.col.UpdateByID(ctx, id, bson.M{"$set": update})
	if err != nil {
		return false, err
	}

	return res.ModifiedCount > 0, nil
}

func (r *Repository[T]) Delete(ctx context.Context, id bson.ObjectID) (bool, error) {
	res, err := r.col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return false, err
	}

	return res.DeletedCount > 0, nil
}
