package user

import (
	"context"
	usermodel "back-core-banjay/models/user"
)

type Service struct{
	repo Repository
}

func NewService(r Repository) *Service { return &Service{repo: r} }

func (s *Service) GetMe(ctx context.Context, id string) (*usermodel.Entity, error) {
	return s.repo.FindByID(ctx, id)
}
