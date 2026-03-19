package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Skill struct {
	ID       bson.ObjectID `bson:"_id,omitempty"      json:"_id"`
	Name     string        `bson:"name,omitempty"     json:"name"`
	Category string        `bson:"category,omitempty" json:"category"`
}

func (s Skill) GetName() string {
	return s.Name
}
