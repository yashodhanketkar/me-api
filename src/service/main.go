package service

import (
	"context"
	"errors"

	"github.com/yashodhanketkar/meapi/src/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Service[T any] struct {
	Repo *repository.Repository[T]
}

func New[T any](repo *repository.Repository[T]) *Service[T] {
	return &Service[T]{Repo: repo}
}

func (s *Service[T]) Create(ctx context.Context, input T) (*bson.ObjectID, error) {
	id, err := s.Repo.Create(ctx, input)
	if err != nil {
		return nil, err
	}

	return id, nil
}

func (s *Service[T]) List(ctx context.Context) ([]T, error) {
	objects, err := s.Repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return objects, nil
}

func (s *Service[T]) Get(ctx context.Context, id string) (*T, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	return s.Repo.FindOne(ctx, bson.M{"_id": objId})
}

func (s *Service[T]) GetByTitle(ctx context.Context, title string) (*T, error) {
	return s.Repo.FindOne(ctx, bson.M{"title": title})
}

func (s *Service[T]) GetByField(ctx context.Context, field string, value string) (*T, error) {
	return s.Repo.FindOne(ctx, bson.M{field: value})
}

func (s *Service[T]) Update(ctx context.Context, id string, update bson.M) (*T, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	delete(update, "_id")
	if len(update) == 0 {
		return nil, errors.New("no data to update")
	}

	updated, err := s.Repo.Update(ctx, objId, update)

	if err != nil {
		return nil, err
	}

	if !updated {
		return nil, errors.New("no new data provided")
	}

	return s.Get(ctx, id)
}

func (s *Service[T]) Delete(ctx context.Context, id string) (bool, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return false, err
	}

	return s.Repo.Delete(ctx, objId)
}
