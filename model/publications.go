package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Publications struct {
	ID          bson.ObjectID `bson:"_id,omitempty"         json:"id"`
	Name        string        `bson:"name,omitempty"        json:"name"`
	Description string        `bson:"description,omitempty" json:"description"`
	Abstract    string        `bson:"abstract,omitempty"    json:"abstract"`
	Authors     []string      `bson:"authors,omitempty"     json:"authors"`
	Date        string        `bson:"date,omitempty"        json:"date"`
	Doi         string        `bson:"doi,omitempty"         json:"doi"`
	Journal     string        `bson:"journal,omitempty"     json:"journal"`
	Featured    bool          `bson:"featured,omitempty"    json:"featured"`
}

func (r Publications) GetName() string {
	return r.Name
}
