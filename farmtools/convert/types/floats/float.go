package floats

import (
	"fmt"
	"strconv"
)

func FromAny(v any) (float64, error) {
	newV := float64(0)

	switch _v := v.(type) {
	case int:
		newV = float64(_v)
	case int64:
		newV = float64(_v)
	case float32:
		newV = float64(_v)
	case float64:
		newV = _v
	case string:
		var err error
		newV, err = strconv.ParseFloat(_v, 64)
		if err != nil {
			return 0, fmt.Errorf("convert float type error[%T %v]: %w", v, v, err)
		}
	default:
		return 0, fmt.Errorf("convert float type error[%T %v]", v, v)
	}

	return newV, nil
}
