package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Project struct {
	ID          bson.ObjectID `bson:"_id,omitempty"         json:"id"`
	Name        string        `bson:"name,omitempty"        json:"name"`
	Description string        `bson:"description,omitempty" json:"description"`
	Start       string        `bson:"start,omitempty"       json:"start"`
	End         string        `bson:"end,omitempty"         json:"end"`
	Links       []string      `bson:"links,omitempty"       json:"links"`
}

func (p Project) GetName() string {
	return p.Name
}
