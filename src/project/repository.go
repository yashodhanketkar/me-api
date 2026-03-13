package project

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
	collection := config.DB.Collection("projects")
	return &repository{col: collection}
}

func (r *repository) create(project Project) (*bson.ObjectID, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := r.col.InsertOne(ctx, project)
	if err != nil {
		return nil, err
	}

	id := cur.InsertedID.(bson.ObjectID)
	return &id, nil
}

func (r *repository) findById(id bson.ObjectID) (*Project, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res := r.col.FindOne(ctx, bson.M{"_id": id})
	var project Project
	if err := res.Decode(&project); err != nil {
		return nil, err
	}

	return &project, nil
}

func (r *repository) findByName(name string) (*Project, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ref := r.col.FindOne(ctx, bson.M{"name": name})
	var project Project
	if err := ref.Decode(&project); err != nil {
		return nil, err
	}

	return &project, nil
}

func (r *repository) findAll() ([]Project, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := r.col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	var projects []Project
	if err := cur.All(ctx, &projects); err != nil {
		return nil, err
	}

	return projects, nil
}

func (r *repository) updateById(id bson.ObjectID, project bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": project}); err != nil {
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
