package glinq

// Dis returns a new collection with duplicate items removed.
//
// The first occurrence of each item is preserved.
func (e *Enumberable[T]) Dis() *Enumberable[T] {
	var result = &Enumberable[T]{}
	seen := map[T]bool{}

	for i := 0; i < len(e.items); i++ {
		if !seen[e.items[i]] {
			seen[e.items[i]] = true
			result.items = append(result.items, e.items[i])
		}
	}

	return result
}
