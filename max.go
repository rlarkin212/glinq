package glinq

// Max returns the largest item in the collection.
// For an empty collection, it returns the zero value of T.
func (e *Enumberable[T]) Max() T {
	n := len(e.items)

	var zero T
	if n == 0 {
		return zero
	}

	switch any(zero).(type) {
	case int:
		max := any(e.items[0]).(int)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case int8:
		max := any(e.items[0]).(int8)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int8)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case int16:
		max := any(e.items[0]).(int16)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int16)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case int32:
		max := any(e.items[0]).(int32)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int32)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case int64:
		max := any(e.items[0]).(int64)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(int64)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case uint:
		max := any(e.items[0]).(uint)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case uint8:
		max := any(e.items[0]).(uint8)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint8)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case uint16:
		max := any(e.items[0]).(uint16)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint16)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case uint32:
		max := any(e.items[0]).(uint32)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint32)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case uint64:
		max := any(e.items[0]).(uint64)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(uint64)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case float32:
		max := any(e.items[0]).(float32)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(float32)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	case float64:
		max := any(e.items[0]).(float64)
		for i := 1; i < n; i++ {
			v := any(e.items[i]).(float64)
			if v > max {
				max = v
			}
		}
		return any(max).(T)
	default:
		return zero
	}
}
