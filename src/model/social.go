package model

type SocialType string

const (
	LinkedIn SocialType = "linkedin"
	Home     SocialType = "home"
	GitHub   SocialType = "github"
	Web      SocialType = "web"
	ORCID    SocialType = "orcid"
)

type Social struct {
	ID   string     `bson:"_id,omitempty"  json:"id"`
	Name string     `bson:"name,omitempty" json:"name"`
	Url  string     `bson:"url,omitempty"  json:"url"`
	Type SocialType `bson:"type,omitempty" json:"type"`
}

func (s Social) GetName() string {
	return s.Name
}
