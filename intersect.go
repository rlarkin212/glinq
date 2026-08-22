package glinq

// Intersect returns items from the receiver that are also present in s.
func (e *Enumberable[T]) Intersect(s []T) *Enumberable[T] {
	var result = &Enumberable[T]{}

	for i := 0; i < len(e.items); i++ {
		for j := 0; j < len(s); j++ {
			if e.items[i] == s[j] {
				result.items = append(result.items, s[j])
			}
		}
	}

	return result
}
