package glinq

// Range returns items whose indexes are between start and end, inclusive.
func (e *Enumberable[T]) Range(start int, end int) *Enumberable[T] {
	var result = &Enumberable[T]{}

	for i := 0; i < len(e.items); i++ {
		if i >= start && i <= end {
			result.items = append(result.items, e.items[i])
		}
	}

	return result
}
