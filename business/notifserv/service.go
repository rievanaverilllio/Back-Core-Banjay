package notifserv

import "context"

type Service struct{}

func New() *Service { return &Service{} }

func (s *Service) Send(ctx context.Context, userID string, msg string) error {
	return nil
}
