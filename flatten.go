package glinq

// Flatten converts a nested slice into a single flat slice.
func Flatten[T any](s [][]T) []T {
	res := []T{}

	for _, x := range s {
		res = append(res, x...)
	}

	return res
}
