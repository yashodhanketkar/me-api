package model

type Skill struct {
	ID       string `bson:"_id,omitempty"      json:"id"`
	Name     string `bson:"name,omitempty"     json:"name"`
	Category string `bson:"category,omitempty" json:"category"`
}

func (s Skill) GetName() string {
	return s.Name
}
