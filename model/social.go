package model

import "go.mongodb.org/mongo-driver/v2/bson"

type SocialType string

const (
	LinkedIn SocialType = "linkedin"
	Home     SocialType = "home"
	GitHub   SocialType = "github"
	Web      SocialType = "web"
	ORCID    SocialType = "orcid"
)

type Social struct {
	ID   bson.ObjectID `bson:"_id,omitempty"  json:"id"`
	Name string        `bson:"name,omitempty" json:"name"`
	Url  string        `bson:"url,omitempty"  json:"url"`
	Type SocialType    `bson:"type,omitempty" json:"type"`
}

func (s Social) GetName() string {
	return s.Name
}

func (s Social) IsValid() bool {
	switch s.Type {
	case LinkedIn, Home, GitHub, Web, ORCID:
		return true
	default:
		return false
	}
}
