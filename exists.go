package glinq

// Exists reports whether item exists in the collection.
func (e *Enumberable[T]) Exists(item T) bool {
	for i := 0; i < len(e.items); i++ {
		if e.items[i] == item {
			return true
		}
	}

	return false
}
