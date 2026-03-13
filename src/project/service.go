package project

import (
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type service struct {
	repo *repository
}

func newService() *service {
	return &service{repo: newRespository()}
}

func (s *service) create(project Project) (*bson.ObjectID, error) {
	project.ID = bson.NewObjectID()
	id, err := s.repo.create(project)

	if err != nil {
		return nil, err
	}

	return id, nil
}

func (s *service) list() ([]Project, error) {
	projects, err := s.repo.findAll()
	if err != nil {
		return nil, err
	}

	return projects, nil
}

func (s *service) get(id string) (*Project, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	project, err := s.repo.findById(objId)
	if err != nil {
		return nil, err
	}

	return project, nil
}

func (s *service) getByName(name string) (*Project, error) {
	project, err := s.repo.findByName(name)
	if err != nil {
		return nil, err
	}

	return project, nil
}

func (s *service) update(id string, update bson.M) (*Project, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	delete(update, "_id")
	if len(update) == 0 {
		return nil, errors.New("no data to update")
	}

	if err := s.repo.updateById(objId, update); err != nil {
		return nil, err
	}

	return s.get(id)
}

func (s *service) delete(id string) error {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	err = s.repo.deleteById(objId)
	if err != nil {
		return err
	}

	return nil
}
