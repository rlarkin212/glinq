package glinq

// Index returns the index of item, or -1 when item is not found.
func (e *Enumberable[T]) Index(item T) int {
	for i := 0; i < len(e.items); i++ {
		if e.items[i] == item {
			return i
		}
	}

	return -1
}
