package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Experience struct {
	ID          bson.ObjectID `bson:"_id,omitempty"         json:"id"`
	Name        string        `bson:"name,omitempty"        json:"name"`
	Company     string        `bson:"company,omitempty"     json:"company"`
	Start       string        `bson:"start,omitempty"       json:"start"`
	End         string        `bson:"end,omitempty"         json:"end"`
	Description string        `bson:"description,omitempty" json:"description"`
}

func (e Experience) GetName() string {
	return e.Name
}
