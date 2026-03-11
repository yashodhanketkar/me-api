package models

import "go.mongodb.org/mongo-driver/v2/bson"

type User struct {
	ID       bson.ObjectID `bson:"_id"      json:"id"`
	Email    string        `bson:"email"    json:"email"`
	Password string        `bson:"password" json:"password"`
}

type CreateUser struct {
	Email    string `bson:"email"    json:"email"`
	Password string `bson:"password" json:"password"`
}
