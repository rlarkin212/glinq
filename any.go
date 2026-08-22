package glinq

// Any reports whether at least one item in the collection satisfies f.
func (e *Enumberable[T]) Any(f func(T) bool) bool {
	for i := 0; i < len(e.items); i++ {
		if f(e.items[i]) {
			return true
		}
	}

	return false
}
