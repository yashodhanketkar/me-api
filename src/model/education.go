package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Education struct {
	ID      bson.ObjectID `bson:"_id,omitempty"     json:"id"`
	Name    string        `bson:"name,omitempty"    json:"name"`
	Degree  string        `bson:"degree,omitempty"  json:"degree"`
	End     string        `bson:"end,omitempty"     json:"end"`
	Grades  string        `bson:"grades,omitempty"  json:"grades"`
	Heading string        `bson:"heading,omitempty" json:"heading"`
}

func (e Education) GetName() string {
	return e.Name
}
