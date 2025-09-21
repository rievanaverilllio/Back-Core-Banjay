package user

import "context"

type Storer interface {
	Save(ctx context.Context, e *Entity) error
}
