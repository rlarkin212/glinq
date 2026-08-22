package glinq

import "errors"

// Last returns the last item in the collection.
// It returns an error when the collection is empty.
func (e *Enumberable[T]) Last() (T, error) {
	var result T

	if len(e.items) == 0 {
		return result, errors.New("collection has 0 items")
	}

	result = e.items[len(e.items)-1]
	return result, nil
}

// LastWhere returns the last item that satisfies f.
// It returns an error when the collection is empty.
func (e *Enumberable[T]) LastWhere(f func(x T) bool) (T, error) {
	var result T

	if len(e.items) == 0 {
		return result, errors.New("collection has 0 items")
	}

	for i := len(e.items) - 1; i >= 0; i-- {
		if f(e.items[i]) {
			result = e.items[i]
			break
		}
	}

	return result, nil
}
