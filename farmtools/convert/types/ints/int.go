package ints

import (
	"fmt"
	"strconv"
)

// FromAny converts a value of any supported type (int, int8-64, float32, float64, string) to int.
func FromAny(v any) (int, error) {
	var err error
	newV := 0

	switch _v := v.(type) {
	case int:
		newV = _v
	case int8:
		newV = int(_v)
	case int16:
		newV = int(_v)
	case int32:
		newV = int(_v)
	case int64:
		newV = int(_v)
	case float32:
		newV = int(_v)
	case float64:
		newV = int(_v)
	case string:
		if _v == "" {
			_v = "0"
		}

		newV, err = strconv.Atoi(_v)
		if err != nil {
			err = fmt.Errorf("convert string to int error %w", err)
		}
	default:
		err = fmt.Errorf("convert int type error[%T %v]", v, v)
	}

	return newV, err
}
