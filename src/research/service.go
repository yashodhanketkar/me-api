package research

import (
	"context"

	"github.com/yashodhanketkar/meapi/src/utils"
)

type service struct {
	repo *repository
}

func newService(repo *repository) *service {
	return &service{repo: repo}
}

func (s *service) create(ctx context.Context, research Research) error {
	if err := utils.Validator(research); err != nil {
		return err
	}

	return s.repo.insert(ctx, research)
}

func (s *service) list(ctx context.Context) ([]Research, error) {
	return s.repo.retrive(ctx)
}
