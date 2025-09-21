package user

import (
	"context"
	usermodel "back-core-banjay/models/user"
)

type Repository interface {
	FindByID(ctx context.Context, id string) (*usermodel.Entity, error)
}

type InMemoryRepo struct{}

func NewInMemoryRepo() *InMemoryRepo { return &InMemoryRepo{} }

func (r *InMemoryRepo) FindByID(ctx context.Context, id string) (*usermodel.Entity, error) {
	return &usermodel.Entity{ID: id, Email: "demo@example.com"}, nil
}
