package glinq

// Reduce aggregates items into a single value using f, starting with initial.
func (e *Enumberable[T]) Reduce(f func(x T, y T) T, initial T) T {
	result := initial
	for i := 0; i < len(e.items); i++ {
		result = f(result, e.items[i])
	}

	return result
}
