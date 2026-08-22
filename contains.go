package glinq

// Contains reports whether item exists in the collection.
func (e *Enumberable[T]) Contains(item T) bool {
	for i := 0; i < len(e.items); i++ {
		if e.items[i] == item {
			return true
		}
	}

	return false
}
