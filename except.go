package glinq

// Except returns items from the receiver that are not present in s.
func (e *Enumberable[T]) Except(s []T) *Enumberable[T] {
	var result = &Enumberable[T]{}
	excluded := map[T]bool{}

	for i := 0; i < len(s); i++ {
		excluded[s[i]] = true
	}

	for i := 0; i < len(e.items); i++ {
		if !excluded[e.items[i]] {
			result.items = append(result.items, e.items[i])
		}
	}

	return result
}
