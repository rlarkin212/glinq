package glinq

// Sum returns the sum of items in the collection.
// For an empty collection, it returns the zero value of T.
func (e *Enumberable[T]) Sum() T {
	var zero T

	switch any(zero).(type) {
	case int:
		var sum int
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(int)
		}
		return any(sum).(T)
	case int8:
		var sum int8
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(int8)
		}
		return any(sum).(T)
	case int16:
		var sum int16
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(int16)
		}
		return any(sum).(T)
	case int32:
		var sum int32
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(int32)
		}
		return any(sum).(T)
	case int64:
		var sum int64
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(int64)
		}
		return any(sum).(T)
	case uint:
		var sum uint
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(uint)
		}
		return any(sum).(T)
	case uint8:
		var sum uint8
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(uint8)
		}
		return any(sum).(T)
	case uint16:
		var sum uint16
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(uint16)
		}
		return any(sum).(T)
	case uint32:
		var sum uint32
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(uint32)
		}
		return any(sum).(T)
	case uint64:
		var sum uint64
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(uint64)
		}
		return any(sum).(T)
	case float32:
		var sum float32
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(float32)
		}
		return any(sum).(T)
	case float64:
		var sum float64
		for i := 0; i < len(e.items); i++ {
			sum += any(e.items[i]).(float64)
		}
		return any(sum).(T)
	default:
		return zero
	}
}
