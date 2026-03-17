package repository

import (
	"github.com/yashodhanketkar/meapi/src/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type SkillRepository struct {
	*Repository[model.Skill]
}

func NewSkillRepository(col *mongo.Collection) *SkillRepository {
	return &SkillRepository{
		Repository: New[model.Skill](col),
	}
}
