package model

import "go.mongodb.org/mongo-driver/v2/bson"

// used to exposed all fields - internal use only
type User struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email    string        `bson:"email"         json:"email"`
	Password string        `bson:"password"      json:"password"`
}

// sensitive data is hidden - used in response
type UserDisplay struct {
	ID    bson.ObjectID `bson:"_id"   json:"id"`
	Email string        `bson:"email" json:"email"`
}

// removes sensitive data
func (u User) ToDisplay() any {
	return &UserDisplay{
		ID:    u.ID,
		Email: u.Email,
	}
}

func (u User) GetName() string {
	return u.Email
}
