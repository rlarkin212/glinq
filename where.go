package glinq

// Where returns a new collection containing items that satisfy f.
func (e *Enumberable[T]) Where(f func(T) bool) *Enumberable[T] {
	var result = &Enumberable[T]{}

	for i := 0; i < len(e.items); i++ {
		if f(e.items[i]) {
			result.items = append(result.items, e.items[i])
		}
	}

	return result
}
