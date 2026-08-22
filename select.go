package glinq

// Select projects each item in the collection using f.
func (e *Enumberable[T]) Select[T2 comparable](f func(T) T2) *Enumberable[T2] {
	var result = &Enumberable[T2]{}

	for i := 0; i < len(e.items); i++ {
		val := f(e.items[i])
		result.items = append(result.items, val)
	}

	return result
}
