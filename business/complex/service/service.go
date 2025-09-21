package service

import "context"

type Service struct{}

func New() *Service { return &Service{} }

func (s *Service) Do(ctx context.Context, name string) error {
	return nil
}
