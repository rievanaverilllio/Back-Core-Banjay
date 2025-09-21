package port

type ComplexStorer interface {
	SaveThing(name string) error
}
