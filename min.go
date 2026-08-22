package glinq

// Min returns the smallest item in the collection.
// For an empty collection, it returns the zero value of T.
func (e *Enumberable[T]) Min() T {
	n := len(e.items)

	var zero T
	if n == 0 {
		return zero
	}

	switch any(zero).(type) {
	case int:
		min := any(e.items[0]).(int)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case int8:
		min := any(e.items[0]).(int8)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int8)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case int16:
		min := any(e.items[0]).(int16)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int16)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case int32:
		min := any(e.items[0]).(int32)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int32)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case int64:
		min := any(e.items[0]).(int64)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int64)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case uint:
		min := any(e.items[0]).(uint)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case uint8:
		min := any(e.items[0]).(uint8)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint8)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case uint16:
		min := any(e.items[0]).(uint16)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint16)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case uint32:
		min := any(e.items[0]).(uint32)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint32)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case uint64:
		min := any(e.items[0]).(uint64)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint64)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case float32:
		min := any(e.items[0]).(float32)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(float32)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	case float64:
		min := any(e.items[0]).(float64)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(float64)
			if v < min {
				min = v
			}
		}
		return any(min).(T)
	default:
		return zero
	}
}
