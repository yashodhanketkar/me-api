package service

import (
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

func (s *Service[T]) Create(input T) (*bson.ObjectID, error) {
	id, err := s.Repo.Create(input)
	if err != nil {
		return nil, err
	}

	return id, nil
}

func (s *Service[T]) List() ([]T, error) {
	objects, err := s.Repo.FindAll()
	if err != nil {
		return nil, err
	}

	return objects, nil
}

func (s *Service[T]) Get(id string) (*T, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	return s.Repo.FindOne(bson.M{"_id": objId})
}

func (s *Service[T]) GetByTitle(title string) (*T, error) {
	return s.Repo.FindOne(bson.M{"title": title})
}

func (s *Service[T]) GetByField(field string, value string) (*T, error) {
	return s.Repo.FindOne(bson.M{field: value})
}

func (s *Service[T]) Update(id string, update bson.M) (*T, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	delete(update, "_id")
	if len(update) == 0 {
		return nil, errors.New("no data to update")
	}

	if err := s.Repo.Update(objId, update); err != nil {
		return nil, err
	}

	return s.Get(id)
}

func (s *Service[T]) Delete(id string) (bool, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return false, err
	}

	return s.Repo.Delete(objId)
}
