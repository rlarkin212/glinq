package glinq

// Number represents numeric types supported by arithmetic helpers.
type Number interface {
	uint | uint8 | uint16 | uint32 | uint64 | int | int8 | int16 | int32 | int64 | float32 | float64
}

// Enumberable stores an in-memory collection used by query methods.
type Enumberable[T comparable] struct {
	items []T
}

// ToEnumerable creates a new Enumberable from s.
func ToEnumerable[T comparable](s []T) *Enumberable[T] {
	return &Enumberable[T]{
		items: s,
	}
}

// ToSlice returns the underlying items as a slice.
func (e *Enumberable[T]) ToSlice() []T {
	return e.items
}
