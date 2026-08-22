package glinq

import (
	"errors"
)

// Take returns a new collection containing the first n items.
// It returns an error when the collection is empty or n is out of bounds.
func (e *Enumberable[T]) Take(n int) (*Enumberable[T], error) {
	if len(e.items) == 0 {
		return &Enumberable[T]{}, errors.New("slice has 0 items")
	}

	if n > len(e.items) {
		return &Enumberable[T]{}, errors.New("slice range out of bounds")
	}

	return &Enumberable[T]{
		items: append([]T(nil), e.items[:n]...),
	}, nil
}
