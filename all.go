package glinq

// All reports whether every item in the collection satisfies f.
func (e *Enumberable[T]) All(f func(x T) bool) bool {
	for i := 0; i < len(e.items); i++ {
		if !f(e.items[i]) {
			return false
		}
	}

	return true
}
