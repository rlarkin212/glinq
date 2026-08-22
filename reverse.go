package glinq

// Reverse returns a new collection with items in reverse order.
func (e *Enumberable[T]) Reverse() *Enumberable[T] {
	var result = &Enumberable[T]{}

	for i := len(e.items) - 1; i >= 0; i-- {
		result.items = append(result.items, e.items[i])
	}

	return result
}
