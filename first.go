package glinq

import "errors"

// First returns the first item in the collection.
// It returns an error when the collection is empty.
func (e *Enumberable[T]) First() (T, error) {
	var result T

	if len(e.items) == 0 {
		return result, errors.New("collection has 0 items")
	}

	result = e.items[0]
	return result, nil
}

// FirstWhere returns the first item that satisfies f.
// It returns an error when the collection is empty.
func (e *Enumberable[T]) FirstWhere(f func(x T) bool) (T, error) {
	var result T

	if len(e.items) == 0 {
		return result, errors.New("collection has 0 items")
	}

	for i := 0; i < len(e.items); i++ {
		if f(e.items[i]) {
			result = e.items[i]
			break
		}
	}

	return result, nil
}
