package glinq

import (
	"sort"

	"golang.org/x/exp/constraints"
)

// OrderBy returns a new collection ordered by the selector in ascending order.
// Equal keys preserve their original relative order.
func (e *Enumberable[T]) OrderBy[T2 constraints.Ordered](f func(x T) T2) *Enumberable[T] {
	items := append([]T(nil), e.items...)

	sort.SliceStable(items, func(i, j int) bool {
		item1 := f(items[i])
		item2 := f(items[j])

		return item1 < item2
	})

	return &Enumberable[T]{
		items: items,
	}
}
