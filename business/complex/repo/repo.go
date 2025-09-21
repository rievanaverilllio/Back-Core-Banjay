package repo

import "context"

type Repo struct{}

func New() *Repo { return &Repo{} }

func (r *Repo) SaveThing(ctx context.Context, name string) error {
	return nil
}
