package users

import (
	"github.com/yashodhanketkar/meapi/src/config"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type service struct {
	repo *respository
}

var jwtHandler = config.NewJWTHandler()

func newService() *service {
	return &service{repo: newRespository()}
}

func (s *service) create(user User) (*bson.ObjectID, error) {
	hashedPassword := jwtHandler.Generate(user.Password)
	id, err := s.repo.create(User{
		ID:       bson.NewObjectID(),
		Email:    user.Email,
		Password: hashedPassword,
	})

	if err != nil {
		return nil, err
	}

	return &id, nil
}

func (s *service) list() ([]UserDisplay, error) {
	res, err := s.repo.findAll()
	if err != nil {
		return nil, err
	}

	var users = make([]UserDisplay, len(res))

	for i, u := range res {
		users[i] = *u.ToDisplay()
	}

	return users, nil
}

func (s *service) get(id string) (*UserDisplay, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.findById(objId)
	if err != nil {
		return nil, err
	}

	return user.ToDisplay(), nil
}

func (s *service) update(id string, input User) (*UserDisplay, error) {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	updateData := bson.M{}

	if input.Email != "" {
		updateData["email"] = input.Email
	}

	if input.Password != "" {
		updateData["password"] = jwtHandler.Generate(input.Password)
	}

	if err := s.repo.updateById(objId, updateData); err != nil {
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
