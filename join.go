package glinq

// Join concatenates the provided slices into a new collection.
func (e *Enumberable[T]) Join(s ...[]T) *Enumberable[T] {
	var result = &Enumberable[T]{}

	for i := 0; i < len(s); i++ {
		result.items = append(result.items, s[i]...)
	}

	return result
}

// JoinWhere concatenates provided slices and keeps items that satisfy f.
func (e *Enumberable[T]) JoinWhere(f func(x T) bool, s ...[]T) *Enumberable[T] {
	var result = &Enumberable[T]{}

	for i := 0; i < len(s); i++ {
		for j := 0; j < len(s[i]); j++ {
			item := s[i][j]
			if f(item) {
				result.items = append(result.items, item)
			}
		}
	}

	return result
}
